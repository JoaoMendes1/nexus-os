const OPCOES = [0, 1, 2, 3, 4]

// Quantas repetições ainda dariam para fazer no fim da série. Tocar de novo apaga a resposta.
export function OpcoesSobra({ valor, aoMudar, rotulo }: { valor: number | null; aoMudar: (v: number | null) => void; rotulo?: string }) {
  return (
    <div role="group" aria-label={rotulo} className="flex gap-2">
      {OPCOES.map((v) => (
        <button
          key={v}
          type="button"
          aria-pressed={valor === v}
          onClick={() => aoMudar(valor === v ? null : v)}
          className={`numero min-h-11 flex-1 rounded-xl border py-2 font-semibold ${
            valor === v ? 'border-text bg-text text-bg' : 'border-border bg-surface'
          }`}
        >
          {v === 4 ? '4+' : v}
        </button>
      ))}
    </div>
  )
}
