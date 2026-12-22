import { Activity, HeartPulse, Moon, Trash2, type LucideIcon } from 'lucide-react'
import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { academia } from '../academia/api'
import { lerDia } from '../academia/formato'
import { duracao, TIPOS_DE_CARDIO } from '../agenda/api'
import { EscolherEsforco } from '../agenda/Esforco'
import type { Esforco, TipoDeCardio } from '../agenda/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { botaoSecundario, campo } from '../components/ui/classes'
import { treinador as api } from './api'
import type { Dor, Nivel3, TipoDeDor, Treinador } from './tipos'

export const chip =
  'rounded-full border border-border bg-surface-2 px-4 py-2.5 text-sm font-semibold hover:border-xp disabled:opacity-60'

type Painel = 'acordei' | 'dor' | 'esporte'

// O que o app não tem como saber sozinho: como a pessoa acordou, o que dói e que esporte vem aí.
// Fica fechado, em três botões: informar é opcional.
export function ComoEstou({
  dados,
  ocupado,
  executar,
}: {
  dados: Treinador
  ocupado: boolean
  executar: (acao: () => Promise<Treinador>) => Promise<boolean>
}) {
  const [aberto, setAberto] = useState<Painel | null>(null)
  const feito = async (acao: () => Promise<Treinador>) => {
    if (await executar(acao)) setAberto(null)
  }
  return (
    <div className="mt-4">
      <div role="group" aria-label="Contar como estou" className="grid grid-cols-3 gap-2">
        <Aba Icone={Moon} rotulo="Como acordei" painel="acordei" aberto={aberto} aoAbrir={setAberto} />
        <Aba Icone={HeartPulse} rotulo="Dor ou lesão" painel="dor" aberto={aberto} aoAbrir={setAberto} />
        <Aba Icone={Activity} rotulo="Vou jogar" painel="esporte" aberto={aberto} aoAbrir={setAberto} />
      </div>
      {aberto && (
        <div className="mt-3 rounded-xl border border-border p-3">
          {aberto === 'acordei' && <Acordei dados={dados} ocupado={ocupado} aoSalvar={(s, d) => void feito(() => api.acordei(s, d))} />}
          {aberto === 'dor' && <EscolherDor ocupado={ocupado} aoVoltar={() => setAberto(null)} aoEscolher={(d) => void feito(() => api.pausar(d))} />}
          {aberto === 'esporte' && <MarcarEsporte dados={dados} ocupado={ocupado} executar={executar} />}
        </div>
      )}
    </div>
  )
}

function Aba({
  Icone,
  rotulo,
  painel,
  aberto,
  aoAbrir,
}: {
  Icone: LucideIcon
  rotulo: string
  painel: Painel
  aberto: Painel | null
  aoAbrir: (p: Painel | null) => void
}) {
  const ligado = aberto === painel
  return (
    <button
      type="button"
      aria-expanded={ligado}
      className={`flex flex-col items-center gap-1 rounded-xl border px-1 py-2.5 text-center text-sm leading-tight font-semibold ${
        ligado ? 'border-xp text-xp' : 'border-border bg-surface-2'
      }`}
      onClick={() => aoAbrir(ligado ? null : painel)}
    >
      <Icone aria-hidden="true" className="size-4" />
      {rotulo}
    </button>
  )
}

function Escala({ rotulo, opcoes, valor, aoMudar }: { rotulo: string; opcoes: [string, string, string]; valor: Nivel3 | null; aoMudar: (v: Nivel3) => void }) {
  return (
    <div role="group" aria-label={rotulo}>
      <p className="mb-1.5 text-sm font-semibold">{rotulo}</p>
      <div className="grid grid-cols-3 gap-2">
        {opcoes.map((o, i) => (
          <button
            key={o}
            type="button"
            aria-pressed={valor === i + 1}
            className={`rounded-xl border px-2 py-2.5 text-sm font-semibold ${valor === i + 1 ? 'border-xp text-xp' : 'border-border bg-surface-2'}`}
            onClick={() => aoMudar((i + 1) as Nivel3)}
          >
            {o}
          </button>
        ))}
      </div>
    </div>
  )
}

function Acordei({ dados, ocupado, aoSalvar }: { dados: Treinador; ocupado: boolean; aoSalvar: (sono: Nivel3, disposicao: Nivel3) => void }) {
  const [sono, setSono] = useState<Nivel3 | null>(dados.checkin?.sono ?? null)
  const [disposicao, setDisposicao] = useState<Nivel3 | null>(dados.checkin?.disposicao ?? null)
  return (
    <div className="flex flex-col gap-3">
      <Escala rotulo="Como você dormiu?" opcoes={['Mal', 'Normal', 'Bem']} valor={sono} aoMudar={setSono} />
      <Escala rotulo="E a disposição?" opcoes={['Baixa', 'Normal', 'Alta']} valor={disposicao} aoMudar={setDisposicao} />
      <button
        type="button"
        className={botaoSecundario}
        disabled={ocupado || !sono || !disposicao}
        onClick={() => sono && disposicao && aoSalvar(sono, disposicao)}
      >
        Salvar
      </button>
    </div>
  )
}

const TIPOS_DE_DOR: { valor: TipoDeDor; rotulo: string; texto: string }[] = [
  { valor: 'dor_muscular', rotulo: 'Dor de treino', texto: 'Músculo dolorido de um ou dois dias atrás' },
  { valor: 'dor', rotulo: 'Dor que incomoda', texto: 'Sem saber bem de onde veio' },
  { valor: 'lesao_leve', rotulo: 'Lesão leve', texto: 'Torceu, puxou, dá para usar com cuidado' },
  { valor: 'lesao', rotulo: 'Lesão', texto: 'Dói para usar no dia a dia' },
]
const REGIOES = ['Joelho', 'Tornozelo', 'Quadril', 'Lombar', 'Ombro', 'Cotovelo', 'Punho', 'Pescoço']
const SINAIS = [
  'Dor muito forte ou que só piora',
  'Inchaço grande ou deformação',
  'Estalo na hora em que machucou',
  'Dormência, formigamento ou perda de força',
  'Não consegue apoiar o peso',
]
const DIAS_DE_PAUSA = [3, 7, 14]

// Dor em passos: o que é, onde e se há sinal de alerta. A dor sem causa clara ainda pergunta por
// quanto tempo; nas outras, o servidor usa o padrão do tipo.
export function EscolherDor({ ocupado, aoVoltar, aoEscolher }: { ocupado: boolean; aoVoltar: () => void; aoEscolher: (d: Dor) => void }) {
  const [tipo, setTipo] = useState<TipoDeDor | null>(null)
  const [onde, setOnde] = useState('')
  const [semSinais, setSemSinais] = useState(false)
  const [grupos, setGrupos] = useState<string[] | null>(null)
  const [erro, setErro] = useState('')
  useEffect(() => {
    academia
      .exercicios()
      .then((lista) => setGrupos([...new Set(lista.flatMap((e) => (e.grupo ? [e.grupo] : [])))].sort((a, b) => a.localeCompare(b))))
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  function voltar() {
    if (semSinais) setSemSinais(false)
    else if (onde) setOnde('')
    else if (tipo) setTipo(null)
    else aoVoltar()
  }

  let pergunta: string
  let opcoes: ReactNode
  if (!tipo) {
    pergunta = 'O que você está sentindo?'
    opcoes = (
      <div className="grid gap-2 sm:grid-cols-2">
        {TIPOS_DE_DOR.map((t) => (
          <button key={t.valor} type="button" className="rounded-xl border border-border bg-surface-2 px-3 py-2.5 text-left hover:border-xp" onClick={() => setTipo(t.valor)}>
            <span className="block font-semibold">{t.rotulo}</span>
            <span className="block text-sm text-text-muted">{t.texto}</span>
          </button>
        ))}
      </div>
    )
  } else if (!onde) {
    pergunta = 'Onde dói?'
    const locais = tipo === 'dor_muscular' ? (grupos ?? []) : [...REGIOES, ...(grupos ?? [])]
    opcoes = (
      <div className="flex flex-wrap gap-2">
        {locais.map((g) => (
          <button
            key={g}
            type="button"
            className={chip}
            disabled={ocupado}
            onClick={() => (tipo === 'dor_muscular' ? aoEscolher({ grupo: g, tipo }) : setOnde(g))}
          >
            {g}
          </button>
        ))}
      </div>
    )
  } else if (!semSinais) {
    pergunta = 'Tem algum destes sinais?'
    opcoes = (
      <>
        <ul className="list-disc pl-5 text-sm text-text-muted">
          {SINAIS.map((s) => (
            <li key={s}>{s}</li>
          ))}
        </ul>
        <div className="mt-3 flex flex-wrap gap-2">
          <button type="button" className={chip} disabled={ocupado} onClick={() => (tipo === 'dor' ? setSemSinais(true) : aoEscolher({ grupo: onde, tipo }))}>
            Nenhum
          </button>
          <button type="button" className={chip} disabled={ocupado} onClick={() => aoEscolher({ grupo: onde, tipo, alerta: true })}>
            Sim, tenho
          </button>
        </div>
      </>
    )
  } else {
    pergunta = `Quantos dias sem forçar ${onde.toLowerCase()}?`
    opcoes = (
      <div className="flex flex-wrap gap-2">
        {DIAS_DE_PAUSA.map((n) => (
          <button key={n} type="button" className={chip} disabled={ocupado} onClick={() => aoEscolher({ grupo: onde, tipo, dias: n })}>
            {n} dias
          </button>
        ))}
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-3">
      <p className="font-semibold">{pergunta}</p>
      {erro && (
        <p role="alert" className="text-sm">
          {erro}
        </p>
      )}
      {opcoes}
      <button type="button" className={`${botaoSecundario} self-start py-2 text-sm`} onClick={voltar}>
        Voltar
      </button>
    </div>
  )
}

const DIAS_DA_SEMANA = ['segunda', 'terça', 'quarta', 'quinta', 'sexta', 'sábado', 'domingo']

function dataLocal(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function MarcarEsporte({
  dados,
  ocupado,
  executar,
}: {
  dados: Treinador
  ocupado: boolean
  executar: (acao: () => Promise<Treinador>) => Promise<boolean>
}) {
  const hoje = dataLocal(new Date())
  const [tipo, setTipo] = useState<TipoDeCardio>('futebol')
  const [minutos, setMinutos] = useState('60')
  const [esforco, setEsforco] = useState<Esforco | null>(null)
  // "" é um dia só (data); 1 a 7 repete toda semana.
  const [semanal, setSemanal] = useState('')
  const [data, setData] = useState(hoje)
  const valor = Number(minutos)
  const valido = valor >= 1 && valor <= 1440 && (semanal !== '' || data >= hoje)

  function marcar(ev: FormEvent) {
    ev.preventDefault()
    if (!valido) return
    void executar(() => api.marcarEsporte({ tipo, minutos: valor, esforco, ...(semanal ? { dia_da_semana: Number(semanal) } : { data }) }))
  }

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-text-muted">Marque o que ainda vai acontecer: os treinos em volta poupam os músculos do jogo.</p>
      {dados.marcadas.length > 0 && (
        <ul aria-label="Esportes marcados" className="flex flex-col gap-2">
          {dados.marcadas.map((m) => (
            <li key={m.id} className="flex items-center gap-2 rounded-xl bg-surface-2 px-3 py-2 text-sm">
              <span className="flex-1">
                <span className="font-semibold">{m.nome}</span>
                {', '}
                {m.dia_da_semana
                  ? `${m.dia_da_semana >= 6 ? 'todo' : 'toda'} ${DIAS_DA_SEMANA[m.dia_da_semana - 1]}`
                  : m.data && lerDia(m.data).toLocaleDateString('pt-BR', { weekday: 'short', day: '2-digit', month: '2-digit' })}
                {`, ${duracao(m.minutos)}`}
              </span>
              <button type="button" className="p-2 text-text-muted" aria-label={`Desmarcar ${m.nome}`} disabled={ocupado} onClick={() => void executar(() => api.desmarcarEsporte(m.id))}>
                <Trash2 aria-hidden="true" className="size-4" />
              </button>
            </li>
          ))}
        </ul>
      )}
      <form onSubmit={marcar} className="flex flex-col gap-2">
        <div className="grid grid-cols-[minmax(0,1fr)_6.5rem] gap-2">
          <select aria-label="Esporte" className={campo} value={tipo} onChange={(e) => setTipo(e.target.value as TipoDeCardio)}>
            {TIPOS_DE_CARDIO.filter((t) => t.tipo !== 'outro').map((t) => (
              <option key={t.tipo} value={t.tipo}>
                {t.nome}
              </option>
            ))}
          </select>
          <input
            aria-label="Duração em minutos"
            className={campo}
            inputMode="numeric"
            value={minutos}
            onChange={(e) => setMinutos(e.target.value.replace(/\D/g, '').slice(0, 4))}
          />
        </div>
        <div className="grid grid-cols-2 gap-2">
          <select aria-label="Quando" className={campo} value={semanal} onChange={(e) => setSemanal(e.target.value)}>
            <option value="">Um dia só</option>
            {DIAS_DA_SEMANA.map((d, i) => (
              <option key={d} value={i + 1}>
                {i >= 5 ? 'Todo' : 'Toda'} {d}
              </option>
            ))}
          </select>
          {semanal === '' && <input type="date" aria-label="Dia do jogo" className={campo} min={hoje} value={data} onChange={(e) => setData(e.target.value)} />}
        </div>
        <EscolherEsforco valor={esforco} aoMudar={setEsforco} />
        <button type="submit" className={botaoSecundario} disabled={ocupado || !valido}>
          Marcar
        </button>
      </form>
    </div>
  )
}
