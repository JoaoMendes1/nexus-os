import { ArrowRight, CalendarPlus, Check, HeartPulse, Minus } from 'lucide-react'
import { Link } from 'react-router'
import { Cartao } from '../components/ui/Cartao'
import { quando } from './formato'
import type { ExercicioFaltando, Reposicao } from './tipos'

// O que ficou sem fazer nos treinos da semana e o destino de cada exercício. A decisão vem
// pronta do servidor (internal/academia/reposicao.go); aqui só se mostra, o que volta primeiro.
const ORDEM = ['repor', 'dor', 'passar', 'coberto'] as const

const ROTULO = { dor: 'Esperar a dor passar', passar: 'Pode passar', coberto: 'Não faz falta' }
const ICONE = { repor: CalendarPlus, dor: HeartPulse, passar: Minus, coberto: Check }

export function OQueFaltou({ reposicao }: { reposicao: Reposicao }) {
  const itens = [...reposicao.exercicios].sort(
    (a, b) => ORDEM.indexOf(a.destino) - ORDEM.indexOf(b.destino) || (a.em?.data ?? '').localeCompare(b.em?.data ?? ''),
  )
  return (
    <Cartao titulo="O que ficou faltando">
      <p>{reposicao.frase}</p>
      <ul className="mt-3">
        {itens.map((f) => (
          <Faltou key={f.exercicio_id} item={f} />
        ))}
      </ul>
    </Cartao>
  )
}

function Faltou({ item: f }: { item: ExercicioFaltando }) {
  const Icone = ICONE[f.destino]
  const volta = f.destino === 'repor' && f.em
  return (
    <li className="flex gap-3 border-t border-border py-3">
      <span
        aria-hidden="true"
        className={`mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-lg ${volta ? 'bg-xp text-bg' : 'bg-surface-2 text-text-muted'}`}
      >
        <Icone className="size-4" />
      </span>
      <span className="min-w-0">
        <span className="block font-semibold">{f.nome}</span>
        <span className={`block text-sm ${volta ? 'font-semibold text-xp' : 'text-text-muted'}`}>
          {volta ? `${f.em!.series} séries ${quando(f.em!.data)}, junto com o ${f.em!.treino}` : ROTULO[f.destino as keyof typeof ROTULO]}
        </span>
        <span className="block text-sm text-text-muted">
          {f.series_que_faltaram < f.series_do_plano && `Faltaram ${f.series_que_faltaram} de ${f.series_do_plano} séries. `}
          {f.porque}
        </span>
      </span>
    </li>
  )
}

// No Início, só a frase: o detalhe fica na tela Treino.
export function AvisoDoQueFaltou({ reposicao }: { reposicao: Reposicao }) {
  const n = reposicao.exercicios.length
  return (
    <Link to="/treino" className="flex items-center gap-3 rounded-2xl border border-border bg-surface p-4 hover:border-xp">
      <span className="min-w-0 flex-1">
        <span className="block font-semibold">
          {n === 1 ? 'Ficou 1 exercício sem terminar' : `Ficaram ${n} exercícios sem terminar`} nesta semana
        </span>
        <span className="block text-sm text-text-muted">{reposicao.frase}</span>
      </span>
      <ArrowRight aria-hidden="true" className="size-5 shrink-0 text-text-muted" />
    </Link>
  )
}
