import { motion } from 'motion/react'
import { mola } from '../components/movimento/molas'
import type { Nivel } from './tipos'

// Barra do nível: quanto do nível atual já foi feito. Sempre dourada (cor do XP). O
// preenchimento entra deslizando da esquerda (transform, não largura) até a fração certa.
export function BarraXP({ nivel, rotulo }: { nivel: Nivel; rotulo: string }) {
  const fracao = nivel.xp_do_nivel > 0 ? Math.min(1, nivel.xp_no_nivel / nivel.xp_do_nivel) : 0
  return (
    <div
      role="progressbar"
      aria-label={rotulo}
      aria-valuemin={0}
      aria-valuemax={nivel.xp_do_nivel}
      aria-valuenow={nivel.xp_no_nivel}
      className="h-2 overflow-hidden rounded-full bg-surface-2"
    >
      <motion.div
        className="h-full rounded-full bg-xp shadow-[0_0_12px_color-mix(in_srgb,var(--color-xp)_60%,transparent)]"
        initial={{ x: '-100%' }}
        animate={{ x: `${(fracao - 1) * 100}%` }}
        transition={{ ...mola.padrao, delay: 0.15 }}
      />
    </div>
  )
}
