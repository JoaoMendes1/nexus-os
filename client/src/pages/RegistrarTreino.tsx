import { Check, ListPlus, Minus, Plus, Trash2, Trophy } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { academia } from '../academia/api'
import { dataRelativa, ehHalter, formatarMeta, formatarNumero, lerNumero, resumirSerie } from '../academia/formato'
import { SeletorExercicio } from '../academia/SeletorExercicio'
import type { Estado, Exercicio, ItemDoDia, SerieFeita, TreinoFeito } from '../academia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { botao, botaoPasso, botaoSecundario, campo } from '../components/ui/classes'

// "Registrar treino que já fiz": o treino inteiro de uma vez, depois de feito. Cada exercício
// vem com o peso da última vez; o usuário diz quantas séries, quantas repetições e ajusta o
// que mudou. "4 × 10 com 60 kg" vira quatro séries iguais; "Variar por série" abre uma linha
// por série, para "12, depois 10, depois 10".

type Linha = { carga: string; reps: string }

type Item = {
  exercicio: Exercicio
  meta: string | null
  ultima: ItemDoDia['ultima_vez']
  feito: boolean
  porSerie: boolean
  quantas: string
  carga: string
  reps: string
  linhas: Linha[]
}

function hojeLocal(deslocamento = 0): string {
  const d = new Date()
  d.setDate(d.getDate() + deslocamento)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

// Carga como se digita na academia: em aparelho por lado, o peso de um lado.
function cargaNaTela(kg: number | null, ex: Exercicio): string {
  if (kg === null) return ''
  return formatarNumero(ex.por_lado ? kg / 2 : kg)
}

function novoItem(ex: Exercicio, base?: ItemDoDia): Item {
  const ultima = base?.ultima_vez ?? null
  const kg = base?.progressao?.carga_kg ?? ultima?.series[0]?.carga_kg ?? base?.alvo.carga_kg ?? null
  return {
    exercicio: ex,
    meta: base ? formatarMeta(base.alvo, ex) : null,
    ultima,
    feito: true,
    porSerie: false,
    quantas: String(base?.alvo.series ?? 3),
    carga: cargaNaTela(kg, ex),
    reps: '',
    linhas: [],
  }
}

function rotuloCarga(ex: Exercicio): string {
  if (!ex.por_lado) return 'Peso (kg)'
  return ehHalter(ex) ? 'Kg em cada halter' : 'Kg de cada lado'
}

// Na tela, o rótulo do peso é sempre "Peso (kg)", com "em cada halter" embaixo: um rótulo de
// duas linhas no celular desalinhava a caixa do peso das de séries e repetições.
function dicaCarga(ex: Exercicio): string | undefined {
  if (!ex.por_lado) return undefined
  return ehHalter(ex) ? 'em cada halter' : 'de cada lado'
}

export function RegistrarTreino() {
  const [parametros] = useSearchParams()
  const [estado, setEstado] = useState<Estado | null>(null)
  const [treinoId, setTreinoId] = useState<number | null>(() => Number(parametros.get('treino')) || null)
  const [itens, setItens] = useState<Item[]>([])
  // ?data=AAAA-MM-DD vem da Agenda ("registrar treino desse dia"); data futura é ignorada.
  const [data, setData] = useState(() => {
    const pedida = parametros.get('data') ?? ''
    return /^\d{4}-\d{2}-\d{2}$/.test(pedida) && pedida <= hojeLocal() ? pedida : hojeLocal()
  })
  const [notas, setNotas] = useState('')
  const [escolhendo, setEscolhendo] = useState(false)
  // Treino cujos exercícios estão na tela; diferente do escolhido enquanto carrega.
  const [carregadoDe, setCarregadoDe] = useState<number | null>(null)
  const [enviando, setEnviando] = useState(false)
  const [erro, setErro] = useState('')
  const [salvo, setSalvo] = useState<TreinoFeito | null>(null)

  useEffect(() => {
    academia
      .estado()
      .then((e) => {
        setEstado(e)
        setTreinoId((atual) => atual ?? e.proximo?.id ?? null)
      })
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  useEffect(() => {
    if (treinoId === null) return
    let vivo = true
    academia
      .modeloDoTreino(treinoId)
      .then((lista) => {
        if (!vivo) return
        setItens(lista.map((b) => novoItem(b.exercicio, b)))
        setCarregadoDe(treinoId)
      })
      .catch((e: unknown) => vivo && setErro(mensagemDeErro(e)))
    return () => {
      vivo = false
    }
  }, [treinoId])

  function mudar(i: number, parte: Partial<Item>) {
    setItens((lista) => lista.map((it, j) => (j === i ? { ...it, ...parte } : it)))
  }

  function variarPorSerie(i: number) {
    const it = itens[i]
    const n = Math.min(Math.max(Number(it.quantas) || 1, 1), 20)
    mudar(i, { porSerie: true, linhas: Array.from({ length: n }, () => ({ carga: it.carga, reps: it.reps })) })
  }

  function mudarLinha(i: number, k: number, parte: Partial<Linha>) {
    mudar(i, { linhas: itens[i].linhas.map((l, j) => (j === k ? { ...l, ...parte } : l)) })
  }

  // Monta as séries de um exercício, ou devolve a mensagem do que está errado.
  function seriesDe(it: Item): SerieFeita[] | string {
    const divisor = it.exercicio.por_lado ? 2 : 1
    const ler = (l: Linha): SerieFeita | string => {
      const c = lerNumero(l.carga)
      const r = lerNumero(l.reps)
      if (l.carga.trim() && c === null) return `${it.exercicio.nome}: o peso precisa ser um número, como 37,5.`
      if (l.reps.trim() && (r === null || !Number.isInteger(r))) return `${it.exercicio.nome}: as repetições precisam ser um número inteiro.`
      if (c === null && r === null) return `${it.exercicio.nome}: informe as repetições ou o peso, ou marque "Não fiz".`
      return { carga_kg: c === null ? null : Math.round(c * divisor * 100) / 100, reps: r }
    }
    if (it.porSerie) {
      const lidas = it.linhas.map(ler)
      const ruim = lidas.find((x) => typeof x === 'string')
      if (ruim) return ruim
      if (lidas.length === 0) return `${it.exercicio.nome}: adicione pelo menos uma série.`
      return lidas as SerieFeita[]
    }
    const n = Number(it.quantas)
    if (!Number.isInteger(n) || n < 1 || n > 20) return `${it.exercicio.nome}: o número de séries vai de 1 a 20.`
    const s = ler({ carga: it.carga, reps: it.reps })
    if (typeof s === 'string') return s
    return Array.from({ length: n }, () => s)
  }

  async function salvar(e: FormEvent) {
    e.preventDefault()
    const exercicios = []
    for (const it of itens.filter((x) => x.feito)) {
      const s = seriesDe(it)
      if (typeof s === 'string') return setErro(s)
      exercicios.push({ exercicio_id: it.exercicio.id, series: s })
    }
    if (exercicios.length === 0) return setErro('Marque pelo menos um exercício que você fez.')
    setErro('')
    setEnviando(true)
    try {
      setSalvo(await academia.registrarFeito({ treino_id: treinoId, data, notas, exercicios }))
    } catch (err) {
      setErro(mensagemDeErro(err))
    } finally {
      setEnviando(false)
    }
  }

  if (salvo) return <TreinoSalvo salvo={salvo} />

  const treinos = estado?.treinos ?? []
  const carregando = treinoId !== null && carregadoDe !== treinoId
  return (
    <>
      <CabecalhoPagina titulo="Registrar treino que já fiz" subtitulo="Conte o treino todo de uma vez. O peso da última vez já vem preenchido." />
      <form onSubmit={salvar} className="mx-auto flex max-w-3xl flex-col gap-4">
        <Cartao titulo="Qual treino e quando">
          {treinos.length > 0 && (
            <div className="flex flex-wrap gap-2" role="group" aria-label="Treino">
              {treinos.map((t) => (
                <button
                  key={t.id}
                  type="button"
                  aria-pressed={treinoId === t.id}
                  onClick={() => setTreinoId(t.id)}
                  className={`rounded-full border px-4 py-2 font-semibold ${
                    treinoId === t.id ? 'border-xp bg-xp text-bg' : 'border-border bg-surface-2'
                  }`}
                >
                  {t.nome}
                </button>
              ))}
            </div>
          )}
          <div className="mt-4 flex flex-wrap items-center gap-2" role="group" aria-label="Dia">
            {[
              ['Hoje', hojeLocal()],
              ['Ontem', hojeLocal(-1)],
            ].map(([rotulo, dia]) => (
              <button
                key={dia}
                type="button"
                aria-pressed={data === dia}
                onClick={() => setData(dia)}
                className={`rounded-full border px-4 py-2 font-semibold ${data === dia ? 'border-text bg-text text-bg' : 'border-border bg-surface-2'}`}
              >
                {rotulo}
              </button>
            ))}
            <input
              type="date"
              className={`${campo} w-auto`}
              value={data}
              max={hojeLocal()}
              onChange={(e) => setData(e.target.value)}
              aria-label="Outro dia"
            />
          </div>
        </Cartao>

        {carregando && <p className="text-text-muted">Carregando os exercícios…</p>}

        {itens.map((it, i) => (
          <Cartao key={`${it.exercicio.id}-${i}`} className={it.feito ? '' : 'opacity-60'}>
            <div className="flex items-start gap-3">
              <div className="min-w-0 flex-1">
                <p className="font-semibold">{it.exercicio.nome}</p>
                <p className="text-sm text-text-muted">
                  {it.meta && <>Meta: {it.meta}</>}
                  {it.meta && it.ultima && ' · '}
                  {it.ultima && (
                    <>
                      Última vez ({dataRelativa(it.ultima.data)}): {it.ultima.series.map((s) => resumirSerie(s, it.exercicio)).join(', ')}
                    </>
                  )}
                </p>
              </div>
              <label className="flex shrink-0 items-center gap-2 text-sm">
                <input type="checkbox" className="size-5" checked={!it.feito} onChange={(e) => mudar(i, { feito: !e.target.checked })} />
                Não fiz
              </label>
            </div>

            {it.feito && !it.porSerie && (
              <div className="mt-3 grid grid-cols-3 gap-2">
                <CampoNumero rotulo="Séries" valor={it.quantas} aoMudar={(v) => mudar(i, { quantas: v })} />
                <CampoNumero
                  rotulo={it.exercicio.unidade_reps === 'segundos' ? 'Segundos' : 'Repetições'}
                  valor={it.reps}
                  dica={it.ultima?.series[0]?.reps != null ? `da última vez: ${it.ultima.series[0].reps}` : undefined}
                  aoMudar={(v) => mudar(i, { reps: v })}
                />
                {it.exercicio.unidade_carga === 'kg' && (
                  <CampoNumero
                    rotulo={rotuloCarga(it.exercicio)}
                    visivel="Peso (kg)"
                    dica={dicaCarga(it.exercicio)}
                    valor={it.carga}
                    decimal
                    aoMudar={(v) => mudar(i, { carga: v })}
                  />
                )}
              </div>
            )}

            {it.feito && it.porSerie && (
              <ol className="mt-3 flex flex-col gap-2">
                {it.linhas.map((l, k) => (
                  <li key={k} className="flex items-end gap-2">
                    <span className="numero w-14 shrink-0 pb-3 text-sm text-text-muted">Série {k + 1}</span>
                    <CampoNumero
                      rotulo={it.exercicio.unidade_reps === 'segundos' ? 'Segundos' : 'Repetições'}
                      valor={l.reps}
                      aoMudar={(v) => mudarLinha(i, k, { reps: v })}
                    />
                    {it.exercicio.unidade_carga === 'kg' && (
                      <CampoNumero rotulo={rotuloCarga(it.exercicio)} valor={l.carga} decimal aoMudar={(v) => mudarLinha(i, k, { carga: v })} />
                    )}
                    <button
                      type="button"
                      className={botaoPasso}
                      aria-label={`Tirar a série ${k + 1}`}
                      onClick={() => mudar(i, { linhas: it.linhas.filter((_, j) => j !== k) })}
                    >
                      <Trash2 aria-hidden="true" className="size-4" />
                    </button>
                  </li>
                ))}
                <li>
                  <button
                    type="button"
                    className="flex items-center gap-1 text-sm font-semibold"
                    onClick={() => mudar(i, { linhas: [...it.linhas, it.linhas.at(-1) ?? { carga: it.carga, reps: it.reps }] })}
                  >
                    <Plus aria-hidden="true" className="size-4" /> Mais uma série
                  </button>
                </li>
              </ol>
            )}

            {it.feito && !it.porSerie && (
              <button type="button" className="mt-2 text-sm text-text-muted underline" onClick={() => variarPorSerie(i)}>
                Variar peso ou repetições por série
              </button>
            )}
          </Cartao>
        ))}

        <button type="button" className={botaoSecundario} onClick={() => setEscolhendo(true)}>
          <ListPlus aria-hidden="true" className="size-5" />
          Adicionar outro exercício
        </button>

        <Cartao titulo="Observações (opcional)">
          <textarea
            className={campo}
            rows={2}
            value={notas}
            onChange={(e) => setNotas(e.target.value)}
            aria-label="Observações"
            placeholder="Ex.: agachamento ainda melhorando a execução"
          />
        </Cartao>

        {erro && (
          <p role="alert" className="rounded-xl border border-forca px-3 py-2 text-sm">
            {erro}
          </p>
        )}
        <button type="submit" className={botao} disabled={enviando || itens.length === 0}>
          <Check aria-hidden="true" className="size-5" />
          Salvar treino
        </button>
      </form>

      {escolhendo && (
        <SeletorExercicio
          titulo="Adicionar exercício"
          ignorar={itens.map((x) => x.exercicio.id)}
          aoEscolher={(ex) => {
            setItens((lista) => [...lista, novoItem(ex)])
            setEscolhendo(false)
          }}
          aoFechar={() => setEscolhendo(false)}
        />
      )}
    </>
  )
}

function CampoNumero({
  rotulo,
  visivel,
  valor,
  dica,
  decimal,
  aoMudar,
}: {
  rotulo: string
  // Rótulo mostrado, quando mais curto que o nome lido pelo leitor de tela.
  visivel?: string
  valor: string
  dica?: string
  decimal?: boolean
  aoMudar: (v: string) => void
}) {
  const passo = (delta: number) => {
    const atual = lerNumero(valor) ?? 0
    aoMudar(formatarNumero(Math.max(0, Math.round((atual + delta) * 100) / 100)))
  }
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-1">
      <span className="text-sm font-medium" aria-hidden="true">
        {visivel ?? rotulo}
      </span>
      <span className="flex items-center gap-1">
        <button type="button" className={`${botaoPasso} hidden sm:flex`} onClick={() => passo(decimal ? -2.5 : -1)} aria-label={`Diminuir ${rotulo}`}>
          <Minus aria-hidden="true" className="size-4" />
        </button>
        <input
          className={`${campo} min-w-0 text-center font-display text-xl font-bold`}
          inputMode={decimal ? 'decimal' : 'numeric'}
          value={valor}
          onChange={(e) => aoMudar(e.target.value)}
          aria-label={rotulo}
        />
        <button type="button" className={`${botaoPasso} hidden sm:flex`} onClick={() => passo(decimal ? 2.5 : 1)} aria-label={`Aumentar ${rotulo}`}>
          <Plus aria-hidden="true" className="size-4" />
        </button>
      </span>
      {dica && <span className="text-xs text-text-muted">{dica}</span>}
    </div>
  )
}

function TreinoSalvo({ salvo }: { salvo: TreinoFeito }) {
  const xp = salvo.concluido.creditos.reduce((t, c) => t + c.xp, 0)
  const recordes = salvo.concluido.recordes
  return (
    <div className="mx-auto max-w-xl">
      <Cartao titulo="Treino salvo" destaque>
        <p className="font-display text-2xl font-bold">
          {salvo.series === 1 ? '1 série registrada' : `${salvo.series} séries registradas`}
        </p>
        <p className="text-text-muted">
          {dataRelativa(salvo.data)}
          {xp > 0 ? ` · +${xp} pontos` : ' · esse dia já tinha um treino com pontos'}
        </p>
        {recordes.length > 0 && (
          <ul className="mt-3 flex flex-col gap-1">
            {recordes.map((r) => (
              <li key={`${r.exercicio_id}-${r.reps}`} className="flex items-center gap-2 text-sm">
                <Trophy aria-hidden="true" className="size-4 text-xp" />
                Recorde em {r.exercicio}: {r.carga_kg !== null ? `${formatarNumero(r.carga_kg)} kg × ` : ''}
                {r.reps}
              </li>
            ))}
          </ul>
        )}
        <Link to="/" className={`${botao} mt-4`}>
          Voltar ao início
        </Link>
      </Cartao>
    </div>
  )
}
