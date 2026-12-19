// Espaço reservado enquanto o dado chega: tem a forma do que vai aparecer, com um brilho
// passando na diagonal. Leitor de tela ouve "Carregando…", não os blocos.
export function Esqueleto({ linhas = 3, className = '' }: { linhas?: number; className?: string }) {
  return (
    <div role="status" className={`flex flex-col gap-3 rounded-2xl border border-border bg-surface p-5 ${className}`}>
      <span className="sr-only">Carregando…</span>
      <span aria-hidden="true" className="esqueleto h-4 w-1/3" />
      <span aria-hidden="true" className="esqueleto h-7 w-2/3" />
      {Array.from({ length: Math.max(0, linhas - 2) }, (_, i) => (
        <span key={i} aria-hidden="true" className={`esqueleto h-4 ${i % 2 ? 'w-1/2' : 'w-5/6'}`} />
      ))}
    </div>
  )
}
