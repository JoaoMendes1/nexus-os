import type { Transition } from 'motion/react'

// Molas do app (docs/DESIGN_TOKENS.md, "Movimento"). Mola em vez de duração fixa: o
// movimento acelera e assenta como um objeto real, e uma interrupção no meio continua
// da velocidade em que estava, sem salto.
export const mola = {
  // Padrão: entra rápido e assenta sem sobra.
  padrao: { type: 'spring', stiffness: 400, damping: 32 },
  // Indicador de aba e item ativo: firme, para não parecer que escorrega.
  deslize: { type: 'spring', stiffness: 500, damping: 38 },
  // Elástica: passa um pouco do ponto e volta (ícone que liga, botão que solta).
  elastica: { type: 'spring', stiffness: 500, damping: 15 },
} satisfies Record<string, Transition>

// Curva "out expo": começa rápida e freia longo. Usada em contagem de número.
export const SAIDA_EXPO = [0.16, 1, 0.3, 1] as const
