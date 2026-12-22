import type { Esforco } from './tipos'

const OPCOES: { valor: Esforco; rotulo: string }[] = [
  { valor: 'leve', rotulo: 'Leve' },
  { valor: 'medio', rotulo: 'Médio' },
  { valor: 'forte', rotulo: 'Forte' },
]

// Como foi o esforço, na escala que qualquer um responde: dava para conversar? Tocar de novo
// desmarca, porque não informar é uma resposta aceita.
export function EscolherEsforco({ valor, aoMudar }: { valor: Esforco | null; aoMudar: (e: Esforco | null) => void }) {
  return (
    <div>
      <div role="group" aria-label="Esforço" className="grid grid-cols-3 gap-2">
        {OPCOES.map((o) => (
          <button
            key={o.valor}
            type="button"
            aria-pressed={valor === o.valor}
            className={`rounded-xl border px-2 py-2.5 text-sm font-semibold ${valor === o.valor ? 'border-xp text-xp' : 'border-border bg-surface-2'}`}
            onClick={() => aoMudar(valor === o.valor ? null : o.valor)}
          >
            {o.rotulo}
          </button>
        ))}
      </div>
      <p className="mt-1 text-xs text-text-muted">Leve: dava para conversar. Forte: faltava fôlego.</p>
    </div>
  )
}
