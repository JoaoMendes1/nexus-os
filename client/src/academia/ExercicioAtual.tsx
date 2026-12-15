import { History, Replace, TrendingUp } from 'lucide-react'
import { useState } from 'react'
import { FormSerie } from './FormSerie'
import { formatarCarga, formatarData, formatarNumero, formatarReps, resumirSerie } from './formato'
import { sugerir } from './sugestao'
import type { Exercicio, ExercicioDaSessao, Progressao, Serie, ValoresSerie } from './tipos'

// O exercício em foco: alvo do plano, séries feitas, formulário da próxima.
export function ExercicioAtual({
  item,
  ocupado,
  aoRegistrar,
  aoCorrigir,
  aoApagar,
  aoTrocar,
}: {
  item: ExercicioDaSessao
  ocupado: boolean
  aoRegistrar: (v: ValoresSerie) => Promise<boolean>
  aoCorrigir: (serie: Serie, v: ValoresSerie) => Promise<boolean>
  aoApagar: (serie: Serie) => void
  aoTrocar: () => void
}) {
  const [corrigindo, setCorrigindo] = useState<Serie | null>(null)
  const ex = item.exercicio
  const ultima = item.series.at(-1)

  return (
    <section aria-label={ex.nome} className="flex flex-col gap-4">
      <header>
        <h2 className="font-display text-2xl font-bold tracking-wide">{ex.nome}</h2>
        {item.substituiu && <p className="text-sm text-text-muted">no lugar de {item.substituiu.nome}</p>}
        {item.alvo && (
          <p className="mt-1 text-text-muted">
            Plano:{' '}
            <span className="numero text-text">
              {item.alvo.series} × {item.alvo.reps_min === item.alvo.reps_max ? item.alvo.reps_min : `${item.alvo.reps_min}–${item.alvo.reps_max}`}
            </span>
            {item.alvo.carga_kg !== null && <> · {formatarCarga(item.alvo.carga_kg, ex)}</>}
          </p>
        )}
        {item.alvo?.notas && <p className="mt-1 text-sm text-text-muted">{item.alvo.notas}</p>}
        {item.progressao && <DicaProgressao p={item.progressao} ex={ex} />}
      </header>

      <div className="lg:hidden">
        <UltimaVez item={item} />
      </div>

      {item.series.length > 0 && (
        <ol className="flex flex-col divide-y divide-border rounded-2xl border border-border bg-surface">
          {item.series.map((s) => (
            <li key={s.id}>
              <button
                type="button"
                onClick={() => setCorrigindo(s)}
                className={`flex w-full items-center gap-3 px-4 py-3 text-left ${corrigindo?.id === s.id ? 'bg-surface-2' : ''}`}
                aria-label={`Série ${s.numero}: ${[formatarCarga(s.carga_kg, ex), formatarReps(s.reps, ex)].filter(Boolean).join(', ')}. Toque para corrigir.`}
              >
                <span className="numero w-6 text-text-muted">{s.numero}</span>
                <span className="numero flex-1">
                  {s.carga_kg !== null && ex.por_lado ? (
                    <>
                      {formatarNumero(s.carga_kg / 2)} kg/lado
                      <span className="block text-xs text-text-muted">total {formatarNumero(s.carga_kg)} kg</span>
                    </>
                  ) : (
                    (formatarCarga(s.carga_kg, ex) ?? '—')
                  )}
                </span>
                <span className="numero font-semibold">{formatarReps(s.reps, ex) ?? '—'}</span>
                {s.rir !== null && <span className="numero text-sm text-text-muted">RIR {s.rir}</span>}
              </button>
            </li>
          ))}
        </ol>
      )}

      {corrigindo ? (
        <FormSerie
          key={`corrigir-${corrigindo.id}`}
          exercicio={ex}
          numero={corrigindo.numero}
          sugestao={{ cargaKg: null, reps: null }}
          corrigindo={corrigindo}
          podeApagar={corrigindo.id === ultima?.id}
          ocupado={ocupado}
          aoEnviar={async (v) => {
            const ok = await aoCorrigir(corrigindo, v)
            if (ok) setCorrigindo(null)
            return ok
          }}
          aoApagar={() => {
            aoApagar(corrigindo)
            setCorrigindo(null)
          }}
          aoCancelar={() => setCorrigindo(null)}
        />
      ) : (
        <FormSerie
          // Muda a chave a cada série nova: o formulário recomeça com a sugestão atualizada.
          key={`nova-${item.id}-${item.series.length}`}
          exercicio={ex}
          numero={item.series.length + 1}
          sugestao={sugerir(item)}
          ocupado={ocupado}
          aoEnviar={aoRegistrar}
        />
      )}

      {item.series.length === 0 && (
        <button type="button" onClick={aoTrocar} className="flex items-center gap-2 self-start text-sm font-semibold text-text-muted">
          <Replace aria-hidden="true" className="size-4" />
          Trocar por outro exercício
        </button>
      )}
    </section>
  )
}

// "Última vez": as séries do mesmo exercício no treino anterior.
export function UltimaVez({ item }: { item: ExercicioDaSessao }) {
  const u = item.ultima_vez
  return (
    <div className="rounded-2xl border border-border bg-surface p-4">
      <p className="mb-2 flex items-center gap-2 text-sm font-semibold text-text-muted">
        <History aria-hidden="true" className="size-4" />
        Última vez{u && <span className="numero font-normal">· {formatarData(u.data)}</span>}
      </p>
      {u ? (
        <ol className="flex flex-wrap gap-2">
          {u.series.map((s, i) => (
            <li key={i} className="numero rounded-lg bg-surface-2 px-2.5 py-1 text-sm">
              {resumirSerie(s, item.exercicio)}
            </li>
          ))}
        </ol>
      ) : (
        <p className="text-sm text-text-muted">Primeira vez deste exercício.</p>
      )}
    </div>
  )
}

// A progressão dupla em uma frase: o que fazer hoje e por quê.
function DicaProgressao({ p, ex }: { p: Progressao; ex: Exercicio }) {
  const anterior = formatarCarga(p.carga_anterior_kg, ex)
  const texto =
    p.acao === 'subir'
      ? p.carga_kg !== null
        ? `Subir para ${formatarCarga(p.carga_kg, ex)} e voltar a ${p.reps_alvo} reps: todas as séries chegaram ao topo com ${anterior}.`
        : `Subir a carga e voltar a ${p.reps_alvo} reps: todas as séries chegaram ao topo com ${anterior}.`
      : `Manter ${anterior} até fazer ${p.reps_alvo} reps em todas as séries.`
  return (
    <p className="mt-2 flex items-start gap-2 rounded-xl bg-surface-2 px-3 py-2 text-sm">
      <TrendingUp aria-hidden="true" className={`mt-0.5 size-4 shrink-0 ${p.acao === 'subir' ? 'text-forca' : 'text-text-muted'}`} />
      <span>
        <span className="font-semibold">Progressão: </span>
        {texto}
      </span>
    </p>
  )
}
