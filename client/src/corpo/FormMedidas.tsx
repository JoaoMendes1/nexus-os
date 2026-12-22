import { Save, X } from 'lucide-react'
import { Fragment, useState, type FormEvent } from 'react'
import { dataRelativa, formatarNumero, lerNumero } from '../academia/formato'
import { BotaoAcao } from '../components/movimento/BotaoAcao'
import { useAcao } from '../components/movimento/useAcao'
import { botao, campo } from '../components/ui/classes'
import { GRUPOS_DO_FORMULARIO, historicoDe, INFO, type Medida, type Registro, type Valores } from './medidas'

type Textos = Partial<Record<Medida, string>>

const textosDe = (v: Valores): Textos => Object.fromEntries(Object.entries(v).map(([k, n]) => [k, formatarNumero(n)]))
const MEDIDAS = GRUPOS_DO_FORMULARIO.flatMap((g) => g.medidas)

// Formulário guiado: ao entrar num campo, o boneco vira para aquela parte e o texto diz onde
// passar a fita. Só vai para o servidor o que foi digitado; a última medida aparece como
// lembrete, nunca preenchida, para não virar "medida de hoje" sem ninguém ter medido.
export function FormMedidas({
  registros,
  hoje,
  inicial,
  aoFocar,
  aoPrever,
  aoSalvar,
  aoFechar,
}: {
  registros: Registro[]
  hoje: string
  inicial: Medida | null
  aoFocar: (m: Medida) => void
  // O que já está digitado e é válido, para o boneco mudar na hora.
  aoPrever: (v: Valores) => void
  aoSalvar: (dia: string, valores: Partial<Record<Medida, number | null>>) => Promise<string | null>
  aoFechar: () => void
}) {
  const doDia = (dia: string) => registros.find((r) => r.data === dia)?.valores ?? {}
  const [dia, setDia] = useState(hoje)
  const [textos, setTextos] = useState<Textos>(() => textosDe(doDia(hoje)))
  const [foco, setFoco] = useState<Medida | null>(inicial)
  const [erro, setErro] = useState<string | null>(null)
  const { estado, rodar, falhar } = useAcao()

  function trocarDia(novo: string) {
    if (!novo) return
    setDia(novo)
    const t = textosDe(doDia(novo))
    setTextos(t)
    aoPrever(validos(t))
  }

  function digitar(m: Medida, texto: string) {
    const t = { ...textos, [m]: texto }
    setTextos(t)
    setErro(null)
    aoPrever(validos(t))
  }

  async function enviar(e: FormEvent) {
    e.preventDefault()
    const antes = doDia(dia)
    const mudou: Partial<Record<Medida, number | null>> = {}
    for (const m of MEDIDAS) {
      const texto = (textos[m] ?? '').trim()
      const problema = problemaEm(m, texto)
      if (problema) {
        setErro(problema)
        falhar()
        document.getElementById(`medida-${m}`)?.focus()
        return
      }
      const v = lerNumero(texto)
      if (v !== null && v !== antes[m]) mudou[m] = v
      if (v === null && antes[m] !== undefined) mudou[m] = null
    }
    if (Object.keys(mudou).length === 0) {
      setErro(Object.keys(antes).length ? 'Nada mudou neste dia.' : 'Preencha pelo menos uma medida.')
      falhar()
      return
    }
    setErro(null)
    await rodar(async () => {
      const problema = await aoSalvar(dia, mudou)
      setErro(problema)
      return problema === null
    })
  }

  return (
    <form onSubmit={(e) => void enviar(e)} noValidate className="flex flex-col gap-4">
      <div className="flex items-end gap-3">
        <label className="flex-1 text-sm font-semibold">
          Dia da medição
          <input type="date" value={dia} max={hoje} onChange={(e) => trocarDia(e.target.value)} className={`${campo} mt-1 font-normal`} />
        </label>
        <button type="button" onClick={aoFechar} aria-label="Fechar sem salvar" className="flex size-12 items-center justify-center rounded-xl border border-border bg-surface-2">
          <X aria-hidden="true" className="size-5" />
        </button>
      </div>

      <p className="text-sm text-text-muted">Preencha só o que você mediu. O que ficar em branco continua com a última medida.</p>

      {GRUPOS_DO_FORMULARIO.map((g) => (
        <fieldset key={g.titulo}>
          <legend className="mb-2 text-xs font-semibold tracking-wider text-text-muted uppercase">{g.titulo}</legend>
          <div className="grid grid-cols-2 gap-x-3 gap-y-3">
            {g.medidas.map((m, i) => {
              const ultima = historicoDe(registros, m)
                .filter((p) => p.data < dia)
                .at(-1)
              // A explicação ocupa a linha de baixo do par, para nenhum campo sair do lugar.
              const doPar = i % 2 === 1 || i === g.medidas.length - 1 ? g.medidas.slice(i - (i % 2), i + 1).find((x) => x === foco) : undefined
              return (
                <Fragment key={m}>
                  <div>
                    <label htmlFor={`medida-${m}`} className="text-sm font-medium">
                      {INFO[m].nome}
                    </label>
                    <div className="relative mt-1">
                      <input
                        id={`medida-${m}`}
                        autoFocus={m === inicial}
                        inputMode="decimal"
                        autoComplete="off"
                        enterKeyHint="next"
                        value={textos[m] ?? ''}
                        onChange={(e) => digitar(m, e.target.value)}
                        onFocus={() => {
                          setFoco(m)
                          aoFocar(m)
                        }}
                        onKeyDown={(e) => {
                          if (e.key !== 'Enter') return
                          const proximo = MEDIDAS[MEDIDAS.indexOf(m) + 1]
                          if (!proximo) return
                          e.preventDefault()
                          document.getElementById(`medida-${proximo}`)?.focus()
                        }}
                        aria-describedby={foco === m ? `como-${m}` : undefined}
                        className={`${campo} numero scroll-mt-[42svh] scroll-mb-48 pr-11 sm:scroll-mt-24 ${foco === m ? 'border-xp' : ''}`}
                      />
                      <span aria-hidden="true" className="absolute inset-y-0 right-3 flex items-center text-sm text-text-muted">
                        {INFO[m].unidade}
                      </span>
                    </div>
                    {ultima && (
                      <p className="mt-1 text-xs text-text-muted">
                        Última: {formatarNumero(ultima.valor)} {INFO[m].unidade}
                        {foco === m && ` (${dataRelativa(ultima.data)})`}
                      </p>
                    )}
                  </div>
                  {doPar && (
                    <p id={`como-${doPar}`} className="entrar-linha col-span-2 -mt-1 rounded-xl bg-surface-2 px-3 py-2 text-sm">
                      {INFO[doPar].como}
                    </p>
                  )}
                </Fragment>
              )
            })}
          </div>
        </fieldset>
      ))}

      <div className="sticky bottom-20 z-10 flex flex-col gap-2 rounded-2xl bg-surface pt-2 pr-14 sm:bottom-0 sm:pr-0">
        {erro && (
          <p role="alert" className="text-sm">
            {erro}
          </p>
        )}
        <BotaoAcao rotulo="Salvar medidas" icone={<Save aria-hidden="true" className="size-5" />} estado={estado} className={botao} />
      </div>
    </form>
  )
}

function problemaEm(m: Medida, texto: string): string | null {
  if (texto === '') return null
  const i = INFO[m]
  const v = lerNumero(texto)
  if (v === null) return `${i.nome}: digite só o número, como 36,5.`
  if (v < i.min || v > i.max) return `${i.nome}: o valor precisa ficar entre ${i.min} e ${i.max} ${i.unidade}.`
  return null
}

function validos(t: Textos): Valores {
  const v: Valores = {}
  for (const m of MEDIDAS) {
    const texto = (t[m] ?? '').trim()
    const n = lerNumero(texto)
    if (n !== null && problemaEm(m, texto) === null) v[m] = n
  }
  return v
}
