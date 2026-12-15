import type { ReactNode } from 'react'

export function Cartao({ titulo, children }: { titulo?: string; children: ReactNode }) {
  return (
    <section className="rounded-2xl border border-border bg-surface p-5">
      {titulo && <h2 className="mb-3 font-display text-base font-semibold tracking-wide text-text-muted">{titulo}</h2>}
      {children}
    </section>
  )
}
