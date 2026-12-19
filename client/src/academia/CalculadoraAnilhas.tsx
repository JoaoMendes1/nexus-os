import { useState } from 'react'

// Calculadora de anilhas por lado para exercícios com barra ou máquina anilhada.
const ANILHAS_PADRAO = [25, 20, 15, 10, 5, 2.5, 1.25]

type Props = {
  cargaTotalKg: number | null
  porLado: boolean
}

function decomporPorLado(pesoPorLado: number): { anilhas: { kg: number; qtd: number }[]; sobra: number } {
  let restante = Math.max(0, Math.round(pesoPorLado * 100) / 100)
  const anilhas: { kg: number; qtd: number }[] = []
  for (const a of ANILHAS_PADRAO) {
    const qtd = Math.floor((restante + 0.0001) / a)
    if (qtd > 0) {
      anilhas.push({ kg: a, qtd })
      restante = Math.round((restante - qtd * a) * 100) / 100
    }
  }
  return { anilhas, sobra: restante }
}

export function CalculadoraAnilhas({ cargaTotalKg, porLado }: Props) {
  const [aberta, setAberta] = useState(false)
  const [pesoBarra, setPesoBarra] = useState(porLado ? 0 : 20)

  if (cargaTotalKg == null || cargaTotalKg <= 0) return null

  const porLadoCalculado = porLado ? cargaTotalKg / 2 : Math.max(0, (cargaTotalKg - pesoBarra) / 2)
  const { anilhas, sobra } = decomporPorLado(porLadoCalculado)

  return (
    <div className="space-y-1.5">
      <button
        type="button"
        onClick={() => setAberta((v) => !v)}
        className="text-xs font-medium text-text-muted underline decoration-dotted underline-offset-4 hover:text-text"
      >
        {aberta ? 'Esconder anilhas' : 'Calcular anilhas por lado'}
      </button>

      {aberta && (
        <div className="rounded-xl border border-border bg-surface-2 px-3 py-2.5 text-xs space-y-2">
          {!porLado && (
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-text-muted">Barra:</span>
              {[20, 12, 10, 0].map((b) => (
                <button
                  key={b}
                  type="button"
                  onClick={() => setPesoBarra(b)}
                  className={`rounded-lg px-2 py-0.5 font-medium ${
                    pesoBarra === b ? 'bg-xp text-bg' : 'border border-border bg-surface text-text-muted'
                  }`}
                >
                  {b === 0 ? 'Sem barra' : `${b} kg`}
                </button>
              ))}
            </div>
          )}

          {porLadoCalculado <= 0 ? (
            <p className="text-text-muted">Só a barra já chega nessa carga.</p>
          ) : (
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-text-muted">Cada lado ({porLadoCalculado.toLocaleString('pt-BR')} kg):</span>
              {anilhas.map((a) => (
                <span
                  key={a.kg}
                  className="rounded-lg border border-border bg-surface px-2 py-0.5 font-semibold text-text tabular-nums"
                >
                  {a.qtd}×{a.kg.toLocaleString('pt-BR')}
                </span>
              ))}
              {sobra > 0 && <span className="text-text-muted">(+{sobra.toLocaleString('pt-BR')} kg)</span>}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
