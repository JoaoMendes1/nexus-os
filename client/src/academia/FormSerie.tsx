import { Flame, Check, Mic, Minus, Plus, Trash2 } from 'lucide-react'
import { motion } from 'motion/react'
import { useEffect, useState, type FormEvent } from 'react'
import { BotaoAcao } from '../components/movimento/BotaoAcao'
import { useAcao } from '../components/movimento/useAcao'
import { mola } from '../components/movimento/molas'
import { SegurarParaConfirmar } from '../components/movimento/SegurarParaConfirmar'
import { botao, botaoPasso, botaoSecundario, campo } from '../components/ui/classes'
import { useAbrirAssistente } from '../ia/assistente'
import { CalculadoraAnilhas } from './CalculadoraAnilhas'
import { ehHalter, formatarNumero, lerNumero, usaAnilhas } from './formato'
import type { Sugestao } from './sugestao'
import type { Exercicio, Serie, ValoresSerie } from './tipos'

const OPCOES_RIR = [0, 1, 2, 3, 4]

// Formulário de uma série: registrar a próxima ou corrigir uma já feita. Em aparelho com
// carga por lado, digita-se o lado (como se pensa na academia) e o app grava o total.
export function FormSerie({
  exercicio,
  numero,
  sugestao,
  cargaDoPlano = false,
  corrigindo,
  podeApagar,
  ocupado,
  acabouDeSalvar = false,
  aoEnviar,
  aoApagar,
  aoCancelar,
}: {
  exercicio: Exercicio
  numero: number
  sugestao: Sugestao
  // A carga que já vem preenchida é a meta do plano, não algo que já foi feito.
  cargaDoPlano?: boolean
  corrigindo?: Serie
  podeApagar?: boolean
  ocupado: boolean
  acabouDeSalvar?: boolean
  aoEnviar: (v: ValoresSerie) => Promise<boolean>
  aoApagar?: () => void
  aoCancelar?: () => void
}) {
  const semCarga = exercicio.unidade_carga === 'peso_corporal'
  const divisor = exercicio.por_lado ? 2 : 1
  const inicial = corrigindo ? { cargaKg: corrigindo.carga_kg, reps: corrigindo.reps } : sugestao

  const cargaInicial = inicial.cargaKg === null ? '' : formatarNumero(inicial.cargaKg / divisor)
  const [carga, setCarga] = useState(cargaInicial)
  const [reps, setReps] = useState(inicial.reps === null ? '' : String(inicial.reps))
  const [rir, setRir] = useState<number | null>(corrigindo?.rir ?? null)
  const [aquecimento, setAquecimento] = useState<boolean>(Boolean(corrigindo?.aquecimento))
  const [erro, setErro] = useState('')
  // "Repetições em reserva" é para quem quer: fica fechado até alguém pedir.
  const [detalhes, setDetalhes] = useState(corrigindo?.rir != null)
  const acao = useAcao()
  const abrirAssistente = useAbrirAssistente()
  const { mostrarOk } = acao
  useEffect(() => {
    if (acabouDeSalvar) mostrarOk()
  }, [acabouDeSalvar, mostrarOk])

  const passo = exercicio.incremento_kg ?? (exercicio.por_lado ? 1.25 : 2.5)
  const unidadeReps = exercicio.unidade_reps === 'segundos' ? 'Segundos' : 'Repetições'
  const rotuloCarga = !exercicio.por_lado ? 'Peso (kg)' : ehHalter(exercicio) ? 'Peso em cada halter (kg)' : 'Peso de cada lado (kg)'
  const cargaAtualTotal = (() => {
    const c = lerNumero(carga)
    return c === null ? null : Math.round(c * divisor * 100) / 100
  })()

  function somarCarga(delta: number) {
    const atual = lerNumero(carga) ?? 0
    setCarga(formatarNumero(Math.max(0, Math.round((atual + delta) * 100) / 100)))
  }
  function somarReps(delta: number) {
    setReps(String(Math.max(0, (Number(reps) || 0) + delta)))
  }

  async function enviar(e: FormEvent) {
    e.preventDefault()
    const c = lerNumero(carga)
    const r = lerNumero(reps)
    const invalido =
      carga.trim() && c === null
        ? 'A carga precisa ser um número, como 37,5.'
        : reps.trim() && (r === null || !Number.isInteger(r))
          ? 'As repetições precisam ser um número inteiro.'
          : c === null && r === null
            ? 'Informe a carga ou as repetições.'
            : ''
    if (invalido) {
      acao.falhar()
      return setErro(invalido)
    }
    setErro('')
    const payload: ValoresSerie = { carga_kg: c === null ? null : Math.round(c * divisor * 100) / 100, reps: r, rir }
    if (aquecimento || corrigindo) payload.aquecimento = aquecimento
    const ok = await acao.rodar(() => aoEnviar(payload))
    if (ok && !corrigindo) {
      setRir(null)
      setAquecimento(false)
    }
  }

  return (
    <form onSubmit={enviar} className="flex flex-col gap-3">
      {corrigindo && <p className="font-display font-semibold">Corrigir série {numero}</p>}
      <div className={`grid gap-3 ${semCarga ? '' : 'sm:grid-cols-2'}`}>
        {!semCarga && (
          <Campo rotulo={cargaDoPlano && carga === cargaInicial ? `${rotuloCarga} · meta do plano` : rotuloCarga}>
            <button type="button" className={botaoPasso} onClick={() => somarCarga(-passo)} aria-label="Diminuir carga">
              <Minus aria-hidden="true" className="size-5" />
            </button>
            <input
              className={`${campo} min-w-0 flex-1 bg-bg text-center font-display text-3xl font-bold`}
              inputMode="decimal"
              value={carga}
              onChange={(e) => setCarga(e.target.value)}
              aria-label={rotuloCarga}
            />
            <button type="button" className={botaoPasso} onClick={() => somarCarga(passo)} aria-label="Aumentar carga">
              <Plus aria-hidden="true" className="size-5" />
            </button>
          </Campo>
        )}
        <Campo rotulo={unidadeReps}>
          <button type="button" className={botaoPasso} onClick={() => somarReps(-1)} aria-label="Diminuir repetições">
            <Minus aria-hidden="true" className="size-5" />
          </button>
          <input
            className={`${campo} min-w-0 flex-1 bg-bg text-center font-display text-3xl font-bold`}
            inputMode="numeric"
            value={reps}
            onChange={(e) => setReps(e.target.value)}
            aria-label={unidadeReps}
          />
          <button type="button" className={botaoPasso} onClick={() => somarReps(1)} aria-label="Aumentar repetições">
            <Plus aria-hidden="true" className="size-5" />
          </button>
        </Campo>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-2">
        <button
          type="button"
          aria-pressed={aquecimento}
          onClick={() => setAquecimento((v) => !v)}
          className={`inline-flex items-center gap-1.5 rounded-xl border px-3 py-1.5 text-xs font-semibold transition-colors ${
            aquecimento
              ? 'border-forca bg-forca/15 text-forca'
              : 'border-border bg-surface-2 text-text-muted hover:text-text'
          }`}
        >
          <Flame aria-hidden="true" className="size-3.5" />
          {aquecimento ? 'Série de aquecimento' : 'Marcar como aquecimento'}
        </button>

        {!detalhes && (
          <button type="button" className="text-xs text-text-muted underline" onClick={() => setDetalhes(true)}>
            Anotar quantas repetições ainda sobravam
          </button>
        )}
      </div>

      {!semCarga && usaAnilhas(exercicio) && <CalculadoraAnilhas cargaTotalKg={cargaAtualTotal} porLado={exercicio.por_lado} />}

      {detalhes && (
      <motion.fieldset initial={{ opacity: 0, y: -8 }} animate={{ opacity: 1, y: 0 }} transition={mola.padrao}>
        <legend className="mb-1 text-sm font-medium">Quantas repetições ainda sobravam? (opcional)</legend>
        <div className="flex gap-2">
          {OPCOES_RIR.map((v) => (
            <button
              key={v}
              type="button"
              aria-pressed={rir === v}
              onClick={() => setRir(rir === v ? null : v)}
              className={`numero flex-1 rounded-xl border py-2 font-semibold ${
                rir === v ? 'border-text bg-text text-bg' : 'border-border bg-surface'
              }`}
            >
              {v}
            </button>
          ))}
        </div>
      </motion.fieldset>
      )}

      <div className="flex gap-2">
        {corrigindo && (
          <button type="button" className={`${botaoSecundario} flex-1`} onClick={aoCancelar}>
            Cancelar
          </button>
        )}
        <BotaoAcao
          className={`${botao} flex-1`}
          disabled={ocupado}
          estado={acao.estado}
          textoOk={corrigindo ? 'Corrigida' : `Série ${numero - 1} salva`}
          icone={<Check aria-hidden="true" className="size-5" />}
          rotulo={corrigindo ? 'Salvar' : `Salvar série ${numero}`}
        />
        {/* No celular, o microfone fica aqui: flutuando, ele cobria o botão de salvar. */}
        {!corrigindo && abrirAssistente && (
          <button
            type="button"
            onClick={abrirAssistente}
            aria-label="Abrir comando de voz e memória"
            className="flex size-12 shrink-0 items-center justify-center rounded-xl border border-border bg-surface-2 text-xp sm:hidden"
          >
            <Mic aria-hidden="true" className="size-5" />
          </button>
        )}
      </div>
      {corrigindo && podeApagar && aoApagar && (
        <SegurarParaConfirmar
          rotulo="Apagar esta série"
          aoConfirmar={aoApagar}
          className="rounded-xl border border-[color-mix(in_srgb,var(--color-forca)_35%,transparent)] py-2.5 text-sm font-semibold text-forca"
        >
          <Trash2 aria-hidden="true" className="size-4" />
          Segure para apagar a série
        </SegurarParaConfirmar>
      )}
      {erro && (
        <p role="alert" className="text-sm">
          {erro}
        </p>
      )}
    </form>
  )
}

function Campo({ rotulo, children }: { rotulo: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <span className="text-sm font-medium" aria-hidden="true">
        {rotulo}
      </span>
      <div className="flex items-center gap-2">{children}</div>
    </div>
  )
}
