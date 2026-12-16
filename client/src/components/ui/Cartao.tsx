import type { ReactNode } from 'react'

// Bloco de conteúdo. O título é um rótulo pequeno, em caixa alta: o conteúdo é o destaque.
export function Cartao({
  titulo,
  children,
  id,
  destaque = false,
  className = '',
}: {
  titulo?: string
  children: ReactNode
  id?: string
  destaque?: boolean
  className?: string
}) {
  return (
    <section
      id={id}
      aria-label={titulo}
      className={`rounded-2xl border p-5 ${
        destaque
          ? 'border-[color-mix(in_srgb,var(--color-xp)_45%,transparent)] bg-[linear-gradient(180deg,color-mix(in_srgb,var(--color-xp)_8%,var(--color-surface)),var(--color-surface))]'
          : 'border-border bg-surface'
      } ${className}`}
    >
      {titulo && <h2 className="mb-3 text-xs font-semibold tracking-wider text-text-muted uppercase">{titulo}</h2>}
      {children}
    </section>
  )
}
