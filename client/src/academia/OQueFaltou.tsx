import { ArrowRight, CalendarPlus, Check, HeartPulse, type LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Cartao } from '../components/ui/Cartao'
import { quando } from './formato'
import type { ExercicioFaltando, Reposicao } from './tipos'

// O que ficou sem fazer nos treinos da semana e o destino de cada exercício. A decisão vem
// pronta do servidor (internal/academia/reposicao.go). À vista fica só o que pede ação: o que
// volta, e quando. O resto é uma linha, com o porquê para quem quiser abrir.
export function OQueFaltou({ reposicao }: { reposicao: Reposicao }) {
  const voltam = reposicao.exercicios
    .filter((f) => f.destino === 'repor' && f.em)
    .sort((a, b) => a.em!.data.localeCompare(b.em!.data))
  const comDor = reposicao.exercicios.filter((f) => f.destino === 'dor')
  const passam = reposicao.exercicios.filter((f) => f.destino === 'passar' || f.destino === 'coberto')
  return (
    <Cartao titulo="O que ficou faltando">
      <ul className="flex flex-col gap-3">
        {voltam.map((f) => (
          <Linha key={f.exercicio_id} Icone={CalendarPlus} volta nome={f.nome}>
            {f.em!.series} séries {quando(f.em!.data)}, junto com o {f.em!.treino}
          </Linha>
        ))}
        {comDor.map((f) => (
          <Linha key={f.exercicio_id} Icone={HeartPulse} nome={f.nome}>
            Volta quando não doer
          </Linha>
        ))}
      </ul>
      {passam.length > 0 && (
        <details className={`text-sm ${voltam.length + comDor.length > 0 ? 'mt-3 border-t border-border pt-3' : ''}`}>
          <summary className="flex cursor-pointer items-center gap-2 text-text-muted">
            <Check aria-hidden="true" className="size-4 shrink-0 text-riqueza" />
            <span className="flex-1">{fraseDosQuePassam(passam, voltam.length + comDor.length > 0)}</span>
            <span className="font-semibold text-text">Por quê?</span>
          </summary>
          <ul className="mt-2">
            {passam.map((f) => (
              <li key={f.exercicio_id} className="border-t border-border py-2">
                <span className="block font-semibold">{f.nome}</span>
                <span className="block text-text-muted">{f.porque}</span>
              </li>
            ))}
          </ul>
        </details>
      )}
    </Cartao>
  )
}

function fraseDosQuePassam(passam: ExercicioFaltando[], temOutros: boolean): string {
  if (passam.length === 1) return `${passam[0].nome} não precisa voltar nesta semana.`
  return `${temOutros ? `Os outros ${passam.length}` : `Os ${passam.length} que faltaram`} não precisam voltar nesta semana.`
}

function Linha({ Icone, nome, volta = false, children }: { Icone: LucideIcon; nome: string; volta?: boolean; children: ReactNode }) {
  return (
    <li className="flex items-center gap-3">
      <span
        aria-hidden="true"
        className={`flex size-9 shrink-0 items-center justify-center rounded-xl ${volta ? 'bg-xp text-bg' : 'bg-surface-2 text-text-muted'}`}
      >
        <Icone className="size-4" />
      </span>
      <span className="min-w-0">
        <span className="block font-semibold">{nome}</span>
        <span className="block text-sm text-text-muted">{children}</span>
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
