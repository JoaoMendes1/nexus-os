import { formatarNumero } from '../academia/formato'

// "+25%", "−5%" ou "0%". Sem casa decimal: a conta é uma estimativa, e a casa sugeriria uma
// precisão que ela não tem.
export function formatarPct(pct: number): string {
  const v = Math.round(pct)
  return `${v > 0 ? '+' : v < 0 ? '−' : ''}${formatarNumero(Math.abs(v))}%`
}
