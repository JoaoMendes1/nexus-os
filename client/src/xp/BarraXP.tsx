import type { Nivel } from './tipos'

// Barra do nível: quanto do nível atual já foi feito. Sempre dourada (cor do XP).
export function BarraXP({ nivel, rotulo }: { nivel: Nivel; rotulo: string }) {
  const fracao = nivel.xp_do_nivel > 0 ? nivel.xp_no_nivel / nivel.xp_do_nivel : 0
  return (
    <div
      role="progressbar"
      aria-label={rotulo}
      aria-valuemin={0}
      aria-valuemax={nivel.xp_do_nivel}
      aria-valuenow={nivel.xp_no_nivel}
      className="h-2 overflow-hidden rounded-full bg-surface-2"
    >
      <div className="h-full rounded-full bg-xp" style={{ width: `${fracao * 100}%` }} />
    </div>
  )
}
