import { expect, it } from 'vitest'
import { formatarPct } from './evolucao'

it('porcentagem com sinal e sem casa decimal', () => {
  expect([25.4, -5.2, 0.3, -0.4].map(formatarPct)).toEqual(['+25%', '−5%', '0%', '0%'])
})
