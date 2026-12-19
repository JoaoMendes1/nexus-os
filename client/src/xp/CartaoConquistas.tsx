import { Cartao } from '../components/ui/Cartao'
import type { Conquista } from './tipos'

type Props = {
  conquistas: Conquista[]
}

export function CartaoConquistas({ conquistas }: Props) {
  if (conquistas.length === 0) return null
  const desbloqueadas = conquistas.filter((c) => c.desbloqueada).length

  return (
    <Cartao className="space-y-3">
      <div className="flex items-baseline justify-between gap-2">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-text-muted">Conquistas da academia</p>
          <p className="text-sm text-text-muted">Marcos de constância e registro (não rendem XP extra)</p>
        </div>
        <span className="text-sm font-bold text-xp tabular-nums">
          {desbloqueadas}/{conquistas.length}
        </span>
      </div>

      <div className="grid gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
        {conquistas.map((c) => {
          const pct = c.meta > 0 ? Math.min(100, Math.round((c.feito / c.meta) * 100)) : 0
          return (
            <div
              key={c.id}
              className={`rounded-xl border p-3 transition-colors ${
                c.desbloqueada
                  ? 'border-xp/50 bg-surface-2'
                  : 'border-border bg-surface opacity-75'
              }`}
            >
              <div className="flex items-start justify-between gap-2">
                <div className="flex items-center gap-2">
                  <span className="text-lg leading-none" aria-hidden="true">
                    {c.icone}
                  </span>
                  <div>
                    <p className="text-sm font-semibold text-text">{c.titulo}</p>
                    <p className="text-xs text-text-muted">{c.descricao}</p>
                  </div>
                </div>
                {c.desbloqueada && (
                  <span className="shrink-0 rounded-full bg-xp/15 px-2 py-0.5 text-[11px] font-semibold text-xp">
                    Feito
                  </span>
                )}
              </div>

              <div className="mt-2.5 space-y-1">
                <div className="h-1.5 overflow-hidden rounded-full bg-border">
                  <div
                    className={`h-full rounded-full transition-all ${c.desbloqueada ? 'bg-xp' : 'bg-forca'}`}
                    style={{ width: `${pct}%` }}
                  />
                </div>
                <p className="text-right text-[11px] text-text-muted tabular-nums">
                  {c.feito}/{c.meta}
                </p>
              </div>
            </div>
          )
        })}
      </div>
    </Cartao>
  )
}
