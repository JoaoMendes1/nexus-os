export function CabecalhoPagina({ titulo, subtitulo }: { titulo: string; subtitulo?: string }) {
  return (
    <header className="mb-6">
      <h1 className="font-display text-3xl font-bold tracking-wide">{titulo}</h1>
      {subtitulo && <p className="mt-1 text-text-muted">{subtitulo}</p>}
    </header>
  )
}
