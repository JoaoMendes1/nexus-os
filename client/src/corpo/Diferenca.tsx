import { formatarNumero } from '../academia/formato'

// Quanto mudou desde a medida anterior. Sem verde nem vermelho: crescer é bom no braço e pode
// não ser na cintura, e o app não sabe o objetivo.
export function Diferenca({ valor, className = '' }: { valor: number | undefined; className?: string }) {
  if (valor === undefined || valor === 0) return null
  return (
    <span className={`numero whitespace-nowrap text-text-muted ${className}`}>
      {valor > 0 ? '+' : '−'}
      {formatarNumero(Math.abs(valor))}
    </span>
  )
}
