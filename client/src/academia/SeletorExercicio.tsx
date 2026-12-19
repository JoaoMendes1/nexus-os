import { Plus, Search, X } from 'lucide-react'
import { motion } from 'motion/react'
import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { mola } from '../components/movimento/molas'
import { mensagemDeErro } from '../auth/passkey'
import { botao, botaoSecundario, campo } from '../components/ui/classes'
import { academia } from './api'
import { lerNumero } from './formato'
import type { Exercicio, UnidadeCarga, UnidadeReps } from './tipos'

// Painel para escolher um exercício do catálogo, ou criar um na hora. Enquanto não existe a
// tela de catálogo, é por aqui que exercício novo nasce.
export function SeletorExercicio({
  titulo,
  ignorar = [],
  grupoPreferido,
  aoEscolher,
  aoFechar,
}: {
  titulo: string
  ignorar?: number[]
  grupoPreferido?: string | null
  aoEscolher: (ex: Exercicio) => void
  aoFechar: () => void
}) {
  const [lista, setLista] = useState<Exercicio[] | null>(null)
  const [busca, setBusca] = useState('')
  const [criando, setCriando] = useState(false)
  const [erro, setErro] = useState('')

  useEffect(() => {
    academia
      .exercicios()
      .then(setLista)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  const filtrados = useMemo(() => {
    const termo = normalizar(busca)
    const pref = grupoPreferido ? normalizar(grupoPreferido) : ''
    const base = (lista ?? []).filter((e) => !ignorar.includes(e.id) && normalizar(e.nome).includes(termo))
    if (!pref) return base
    return [...base].sort((a, b) => {
      const aMesmo = a.grupo && normalizar(a.grupo) === pref ? 0 : 1
      const bMesmo = b.grupo && normalizar(b.grupo) === pref ? 0 : 1
      if (aMesmo !== bMesmo) return aMesmo - bMesmo
      return a.nome.localeCompare(b.nome, 'pt-BR')
    })
  }, [lista, busca, ignorar, grupoPreferido])

  return (
    // O fundo escurece e desfoca aos poucos; o painel sobe com mola e, ao fechar, desce de volta
    // (a saída depende do AnimatePresence de quem abre o painel).
    <motion.div
      className="fixed inset-0 z-20 flex items-end justify-center bg-[color-mix(in_srgb,var(--color-text)_40%,transparent)] sm:items-center"
      initial={{ opacity: 0, backdropFilter: 'blur(0px)' }}
      animate={{ opacity: 1, backdropFilter: 'blur(6px)' }}
      exit={{ opacity: 0, backdropFilter: 'blur(0px)' }}
      transition={{ duration: 0.25 }}
      onClick={(e) => {
        if (e.target === e.currentTarget) aoFechar()
      }}
    >
      <motion.section
        role="dialog"
        aria-modal="true"
        aria-label={titulo}
        initial={{ opacity: 0, y: 40, scale: 0.96 }}
        animate={{ opacity: 1, y: 0, scale: 1 }}
        exit={{ opacity: 0, y: 40, scale: 0.96 }}
        transition={mola.padrao}
        className="flex max-h-[85dvh] w-full max-w-md flex-col gap-3 rounded-t-3xl border border-border bg-surface p-5 pb-[max(1.25rem,env(safe-area-inset-bottom))] sm:rounded-3xl"
      >
        <header className="flex items-center justify-between">
          <h2 className="font-display text-lg font-semibold">{titulo}</h2>
          <button type="button" onClick={aoFechar} className="rounded-lg p-2 text-text-muted" aria-label="Fechar">
            <X aria-hidden="true" className="size-5" />
          </button>
        </header>

        {criando ? (
          <FormNovoExercicio
            nomeInicial={busca}
            aoCriar={aoEscolher}
            aoVoltar={() => setCriando(false)}
          />
        ) : (
          <>
            <label className="relative">
              <span className="sr-only">Buscar exercício</span>
              <Search aria-hidden="true" className="absolute top-3 left-3 size-5 text-text-muted" />
              <input
                className={`${campo} pl-10`}
                placeholder="Buscar exercício"
                value={busca}
                onChange={(e) => setBusca(e.target.value)}
                autoFocus
              />
            </label>
            <ul className="-mx-1 flex min-h-0 flex-col overflow-y-auto">
              {lista === null && !erro && <li className="p-2 text-sm text-text-muted">Carregando…</li>}
              {filtrados.map((e) => (
                <li key={e.id}>
                  <button
                    type="button"
                    onClick={() => aoEscolher(e)}
                    className="w-full rounded-xl px-3 py-3 text-left hover:bg-surface-2 active:scale-[0.98]"
                  >
                    <span className="block font-semibold">{e.nome}</span>
                    {(e.grupo || e.por_lado) && (
                      <span className="text-sm text-text-muted">
                        {[e.grupo, e.por_lado ? 'carga por lado' : null].filter(Boolean).join(' · ')}
                      </span>
                    )}
                  </button>
                </li>
              ))}
              {lista !== null && filtrados.length === 0 && (
                <li className="p-2 text-sm text-text-muted">Nenhum exercício com esse nome.</li>
              )}
            </ul>
            <button type="button" className={botaoSecundario} onClick={() => setCriando(true)}>
              <Plus aria-hidden="true" className="size-5" />
              {busca.trim() ? `Criar “${busca.trim()}”` : 'Criar exercício'}
            </button>
          </>
        )}
        {erro && (
          <p role="alert" className="text-sm">
            {erro}
          </p>
        )}
      </motion.section>
    </motion.div>
  )
}

function FormNovoExercicio({
  nomeInicial,
  aoCriar,
  aoVoltar,
}: {
  nomeInicial: string
  aoCriar: (ex: Exercicio) => void
  aoVoltar: () => void
}) {
  const [nome, setNome] = useState(nomeInicial.trim())
  const [unidadeCarga, setUnidadeCarga] = useState<UnidadeCarga>('kg')
  const [unidadeReps, setUnidadeReps] = useState<UnidadeReps>('reps')
  const [porLado, setPorLado] = useState(false)
  const [incremento, setIncremento] = useState('')
  const [erro, setErro] = useState('')
  const [ocupado, setOcupado] = useState(false)

  async function criar(e: FormEvent) {
    e.preventDefault()
    const inc = lerNumero(incremento)
    if (incremento.trim() && inc === null) {
      setErro('O incremento precisa ser um número, como 2,5.')
      return
    }
    setOcupado(true)
    setErro('')
    try {
      aoCriar(
        await academia.criarExercicio({
          nome,
          unidade_carga: unidadeCarga,
          unidade_reps: unidadeReps,
          por_lado: unidadeCarga === 'kg' && porLado,
          incremento_kg: unidadeCarga === 'kg' ? inc : null,
        }),
      )
    } catch (e) {
      setErro(mensagemDeErro(e))
      setOcupado(false)
    }
  }

  return (
    <form onSubmit={criar} className="flex flex-col gap-3 overflow-y-auto">
      <label className="flex flex-col gap-1 text-sm font-medium">
        Nome
        <input className={campo} value={nome} onChange={(e) => setNome(e.target.value)} required maxLength={80} autoFocus />
      </label>
      <fieldset className="flex flex-col gap-1 text-sm font-medium">
        <legend className="mb-1">Carga</legend>
        <Opcoes
          nome="unidade-carga"
          valor={unidadeCarga}
          aoMudar={setUnidadeCarga}
          opcoes={[
            ['kg', 'Em kg'],
            ['peso_corporal', 'Peso do corpo'],
          ]}
        />
      </fieldset>
      {unidadeCarga === 'kg' && (
        <>
          <label className="flex items-center gap-3 text-sm font-medium">
            <input type="checkbox" className="size-5" checked={porLado} onChange={(e) => setPorLado(e.target.checked)} />
            Carga anotada por lado (leg press, barra com anilhas)
          </label>
          <label className="flex flex-col gap-1 text-sm font-medium">
            Menor salto de carga, em kg (opcional)
            <input
              className={campo}
              inputMode="decimal"
              placeholder="ex.: 2,5"
              value={incremento}
              onChange={(e) => setIncremento(e.target.value)}
            />
          </label>
        </>
      )}
      <fieldset className="flex flex-col gap-1 text-sm font-medium">
        <legend className="mb-1">Conta</legend>
        <Opcoes
          nome="unidade-reps"
          valor={unidadeReps}
          aoMudar={setUnidadeReps}
          opcoes={[
            ['reps', 'Repetições'],
            ['segundos', 'Segundos'],
          ]}
        />
      </fieldset>
      <div className="flex gap-2">
        <button type="button" className={`${botaoSecundario} flex-1`} onClick={aoVoltar}>
          Voltar
        </button>
        <button type="submit" className={`${botao} flex-1`} disabled={ocupado}>
          Criar
        </button>
      </div>
      {erro && (
        <p role="alert" className="text-sm">
          {erro}
        </p>
      )}
    </form>
  )
}

function Opcoes<T extends string>({
  nome,
  valor,
  aoMudar,
  opcoes,
}: {
  nome: string
  valor: T
  aoMudar: (v: T) => void
  opcoes: [T, string][]
}) {
  return (
    <div className="grid grid-cols-2 gap-2">
      {opcoes.map(([v, rotulo]) => (
        <label
          key={v}
          className={`cursor-pointer rounded-xl border px-3 py-2.5 text-center font-semibold ${
            valor === v ? 'border-text bg-text text-bg' : 'border-border bg-surface-2'
          }`}
        >
          <input type="radio" name={nome} value={v} checked={valor === v} onChange={() => aoMudar(v)} className="sr-only" />
          {rotulo}
        </label>
      ))}
    </div>
  )
}

function normalizar(t: string) {
  return t
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
    .trim()
}
