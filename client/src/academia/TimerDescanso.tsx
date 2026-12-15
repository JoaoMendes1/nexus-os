import { Timer } from 'lucide-react'
import type { Descanso } from './descanso'
import { formatarTempo } from './formato'

// Barra do descanso, presa acima do menu no celular. Aparece só durante o descanso.
export function TimerDescanso({ descanso }: { descanso: Descanso }) {
  if (!descanso.ativo) return null
  const fracao = descanso.total > 0 ? descanso.restante / descanso.total : 0
  return (
    <>
      {/* No celular a barra flutua sobre o fim da página; o espaço evita cobrir o último botão. */}
      <div aria-hidden="true" className="h-20 sm:hidden" />
    <div
      role="timer"
      aria-label="Descanso"
      className="fixed inset-x-0 bottom-[calc(4rem+env(safe-area-inset-bottom))] z-10 px-4 sm:sticky sm:bottom-4 sm:px-0"
    >
      <div className="mx-auto flex max-w-md items-center gap-3 overflow-hidden rounded-2xl border border-border bg-surface-2 p-3 shadow-lg">
        <Timer aria-hidden="true" className="size-5 shrink-0 text-disciplina" />
        <div className="flex-1">
          <p className="numero text-2xl font-bold">{formatarTempo(descanso.restante)}</p>
          <div className="mt-1 h-1.5 rounded-full bg-border">
            <div className="h-full rounded-full bg-disciplina" style={{ width: `${fracao * 100}%` }} />
          </div>
        </div>
        <button type="button" className="rounded-lg px-2 py-2 font-semibold" onClick={() => descanso.ajustar(-15)}>
          −15
        </button>
        <button type="button" className="rounded-lg px-2 py-2 font-semibold" onClick={() => descanso.ajustar(15)}>
          +15
        </button>
        <button type="button" className="rounded-lg px-2 py-2 font-semibold text-text-muted" onClick={descanso.parar}>
          Pular
        </button>
      </div>
    </div>
    </>
  )
}
