import type { LucideIcon } from 'lucide-react'

// Tela sem dado ainda. Mostra o que falta, em vez de inventar números de exemplo.
export function EstadoVazio({ Icone, titulo, texto }: { Icone: LucideIcon; titulo: string; texto: string }) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-2xl border border-dashed border-border px-6 py-12 text-center">
      <Icone aria-hidden="true" className="size-8 text-text-muted" />
      <p className="font-semibold">{titulo}</p>
      <p className="max-w-sm text-sm text-text-muted">{texto}</p>
    </div>
  )
}
