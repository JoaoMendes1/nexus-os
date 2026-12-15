import type { ReactNode } from 'react'

export function CabecalhoPagina({ titulo, subtitulo, acao }: { titulo: string; subtitulo?: string; acao?: ReactNode }) {
  return (
    <header className="mb-6 flex flex-wrap items-end gap-3">
      <div className="min-w-0 flex-1">
        <h1 className="font-display text-3xl font-bold tracking-wide">{titulo}</h1>
        {subtitulo && <p className="mt-1 text-text-muted">{subtitulo}</p>}
      </div>
      {acao}
    </header>
  )
}
