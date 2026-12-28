import { Play, Timer, Volume2, VolumeX } from 'lucide-react'
import { DESCANSO_PADRAO_S, type Descanso } from './descanso'
import { formatarDescanso, formatarTempo } from './formato'

// Descanso entre séries. No celular, barra presa no topo, só durante o
// descanso: embaixo ela cobriria o botão de salvar e ficaria sob o microfone. No
// notebook, um cartão fixo na coluna da direita, que mostra o descanso do plano enquanto parado.
export function TimerDescanso({
  descanso,
  variante = 'barra',
  padraoS,
}: {
  descanso: Descanso
  variante?: 'barra' | 'cartao'
  padraoS?: number
}) {
  const fracao = descanso.total > 0 ? descanso.restante / descanso.total : 0

  if (variante === 'cartao') {
    return (
      <section aria-label="Descanso" className="rounded-2xl border border-border bg-surface p-5">
        <div className="flex items-center justify-between gap-2">
          <p className="text-xs font-semibold tracking-wider text-text-muted uppercase">Descanso</p>
          <button
            type="button"
            onClick={descanso.alternarSom}
            aria-label={descanso.somAtivo ? 'Silenciar aviso do descanso' : 'Ativar som do descanso'}
            className="rounded-lg p-1 text-text-muted hover:bg-surface-2 hover:text-text"
          >
            {descanso.somAtivo ? <Volume2 className="size-4" /> : <VolumeX className="size-4" />}
          </button>
        </div>
        {descanso.ativo ? (
          <div role="timer" aria-label="Descanso">
            <p className="numero text-center font-display text-6xl font-bold text-disciplina">{formatarTempo(descanso.restante)}</p>
            <div className="mt-2 h-1.5 rounded-full bg-surface-2">
              <div className="h-full rounded-full bg-disciplina" style={{ width: `${fracao * 100}%` }} />
            </div>
            <div className="mt-3 flex justify-center gap-2 text-sm font-semibold">
              <button type="button" className="rounded-lg px-3 py-1.5 hover:bg-surface-2" onClick={() => descanso.ajustar(-15)}>
                −15 s
              </button>
              <button type="button" className="rounded-lg px-3 py-1.5 hover:bg-surface-2" onClick={() => descanso.ajustar(15)}>
                +15 s
              </button>
              <button type="button" className="rounded-lg px-3 py-1.5 text-text-muted hover:bg-surface-2" onClick={descanso.parar}>
                Pular
              </button>
            </div>
          </div>
        ) : (
          <div className="mt-2 space-y-3">
            <p className="text-sm text-text-muted">
              {padraoS ? `${formatarDescanso(padraoS)} entre as séries. ` : ''}Começa sozinho quando você salva uma série.
            </p>
            <button
              type="button"
              onClick={() => descanso.iniciar(padraoS ?? DESCANSO_PADRAO_S)}
              className="inline-flex items-center gap-1.5 rounded-xl border border-border bg-surface-2 px-3 py-1.5 text-xs font-semibold text-text hover:border-disciplina"
            >
              <Play aria-hidden="true" className="size-3.5 text-disciplina" />
              Iniciar {formatarDescanso(padraoS ?? DESCANSO_PADRAO_S)}
            </button>
          </div>
        )}
      </section>
    )
  }

  if (!descanso.ativo) return null
  return (
    <div
      role="timer"
      aria-label="Descanso"
      className="sticky top-[calc(0.5rem+env(safe-area-inset-top))] z-10"
    >
      <div className="mx-auto flex max-w-md items-center gap-2.5 overflow-hidden rounded-2xl border border-border bg-surface-2 p-3 shadow-lg">
        <Timer aria-hidden="true" className="size-5 shrink-0 text-disciplina" />
        <div className="flex-1">
          <p className="numero text-2xl font-bold">{formatarTempo(descanso.restante)}</p>
          <div className="mt-1 h-1.5 rounded-full bg-border">
            <div className="h-full rounded-full bg-disciplina" style={{ width: `${fracao * 100}%` }} />
          </div>
        </div>
        <button
          type="button"
          onClick={descanso.alternarSom}
          aria-label={descanso.somAtivo ? 'Silenciar aviso do descanso' : 'Ativar som do descanso'}
          className="rounded-lg p-1.5 text-text-muted"
        >
          {descanso.somAtivo ? <Volume2 className="size-4" /> : <VolumeX className="size-4" />}
        </button>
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
  )
}
