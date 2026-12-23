// Passo a passo curto, no lugar em que a pessoa vai agir.
export function Guia({ titulo, passos }: { titulo: string; passos: string[] }) {
  return (
    <section aria-label={titulo} className="rounded-xl border border-xp/60 bg-surface-2 p-4 text-sm">
      <h3 className="mb-2 font-semibold">{titulo}</h3>
      <ol className="flex flex-col gap-2">
        {passos.map((p, i) => (
          <li key={p} className="flex gap-3">
            <span aria-hidden="true" className="numero flex size-6 shrink-0 items-center justify-center rounded-full bg-xp text-xs font-bold text-bg">
              {i + 1}
            </span>
            <span className="pt-0.5">{p}</span>
          </li>
        ))}
      </ol>
    </section>
  )
}
