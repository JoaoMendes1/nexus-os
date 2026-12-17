import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { URL_CLAUDE } from './conexaoClaude'

// Atalho "Falar com o Claude": com o app conectado, abre o Claude fora do NexusOS (nova aba
// ou o app no celular); sem conexão, leva ao passo a passo em Ajustes.
export function LinkClaude({
  conectado,
  className,
  title,
  children,
}: {
  conectado: boolean
  className: string
  title?: string
  children: ReactNode
}) {
  if (conectado) {
    return (
      <a href={URL_CLAUDE} target="_blank" rel="noopener noreferrer" title={title} className={className}>
        {children}
      </a>
    )
  }
  return (
    <Link to="/ajustes#claude" title={title} className={className}>
      {children}
    </Link>
  )
}
