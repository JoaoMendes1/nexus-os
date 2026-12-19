import { History, Lightbulb, Pencil, Replace } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { CheckDesenhado } from '../components/movimento/BotaoAcao'
import { FormSerie } from './FormSerie'
import { dataRelativa, descreverSerie, formatarCarga, formatarDescanso, formatarMeta, ondeVaiACarga, resumirSerie } from './formato'
import { sugerir } from './sugestao'
import type { ExercicioDaSessao, Serie, ValoresSerie } from './tipos'

// O exercício em foco: o que fazer (em uma frase), as séries feitas e a próxima.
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
  // Número da série que acabou de ser salva: o formulário seguinte nasce mostrando "salva".
  const [salvaAgora, setSalvaAgora] = useState<number | null>(null)
  const ex = item.exercicio
  const ultima = item.series.at(-1)
  const alvo = item.alvo
  const carga = formatarCarga(item.progressao?.carga_kg ?? alvo?.carga_kg ?? null, ex)
  const proxima = item.series.length + 1
  const pendentes = Math.max(0, (alvo?.series ?? 0) - proxima)

  return (
    <section aria-label={ex.nome} className="flex flex-col gap-4 rounded-2xl border border-border bg-surface p-5 lg:p-6">
      <header>
        <h2 className="font-display text-2xl font-bold tracking-wide lg:text-3xl">{ex.nome}</h2>
        {item.substituiu && <p className="text-sm text-text-muted">no lugar de {item.substituiu.nome}</p>}
        {alvo && (
          <p className="mt-2 text-lg">
            Faça <strong>{formatarMeta(alvo, ex, true)}</strong>
            {carga && (
              <>
                {' '}
                com <strong>{carga}</strong>
              </>
            )}
            .
          </p>
        )}
        {(alvo?.notas || alvo?.descanso_s) && (
          <p className="mt-1 text-sm text-text-muted">
            {[alvo.notas, alvo.descanso_s ? `Descanso de ${formatarDescanso(alvo.descanso_s)}.` : null].filter(Boolean).join(' ')}
          </p>
        )}
      </header>

      <div className="flex flex-col gap-4 lg:hidden">
        <Dica item={item} />
        <UltimaVez item={item} />
      </div>

      <ol className="flex flex-col">
        {item.series.map((s) => (
          <li key={s.id} className="entrar-linha border-t border-border first:border-t-0">
            {corrigindo?.id === s.id ? (
              <div className="py-3">
                <FormSerie
                  key={`corrigir-${s.id}`}
                  exercicio={ex}
                  numero={s.numero}
                  sugestao={{ cargaKg: null, reps: null }}
                  corrigindo={s}
                  podeApagar={s.id === ultima?.id}
                  ocupado={ocupado}
                  aoEnviar={async (v) => {
                    const ok = await aoCorrigir(s, v)
                    if (ok) setCorrigindo(null)
                    return ok
                  }}
                  aoApagar={() => {
                    aoApagar(s)
                    setCorrigindo(null)
                  }}
                  aoCancelar={() => setCorrigindo(null)}
                />
              </div>
            ) : (
              <button
                type="button"
                onClick={() => setCorrigindo(s)}
                className="flex w-full items-center gap-3 py-3 text-left"
                aria-label={`Série ${s.numero}: ${descreverSerie(s, ex)}. Toque para corrigir.`}
              >
                <span aria-hidden="true" className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-riqueza text-bg">
                  <CheckDesenhado className="size-4" />
                </span>
                <span className="flex-1">
                  <span className="block font-semibold">Série {s.numero}</span>
                  <span className="text-sm text-text-muted">{descreverSerie(s, ex)}</span>
                </span>
                <Pencil aria-hidden="true" className="size-4 text-text-muted" />
              </button>
            )}
          </li>
        ))}

        {!corrigindo && (
          <li className="border-t border-border py-3 first:border-t-0">
            <p className="mb-3 flex items-center gap-3">
              <span aria-hidden="true" className="numero flex size-8 items-center justify-center rounded-lg bg-xp font-bold text-bg">
                {proxima}
              </span>
              <span className="font-semibold">
                Série {proxima} <span className="font-normal text-text-muted">agora</span>
              </span>
            </p>
            <FormSerie
              // Muda a chave a cada série nova: o formulário recomeça com a sugestão atualizada.
              key={`nova-${item.id}-${item.series.length}`}
              exercicio={ex}
              numero={proxima}
              sugestao={sugerir(item)}
              ocupado={ocupado}
              acabouDeSalvar={salvaAgora === proxima - 1}
              aoEnviar={async (v) => {
                const numero = proxima
                const ok = await aoRegistrar(v)
                if (ok) setSalvaAgora(numero)
                return ok
              }}
            />
          </li>
        )}

        {Array.from({ length: corrigindo ? 0 : pendentes }, (_, i) => (
          <li key={`falta-${i}`} className="flex items-center gap-3 border-t border-border py-3 text-text-muted">
            <span aria-hidden="true" className="numero flex size-8 items-center justify-center rounded-lg bg-surface-2 font-bold">
              {proxima + i + 1}
            </span>
            <span className="font-semibold">Série {proxima + i + 1}</span>
          </li>
        ))}
      </ol>

      {item.series.length === 0 && (
        <button type="button" onClick={aoTrocar} className="flex items-center gap-2 self-start text-sm font-semibold text-text-muted">
          <Replace aria-hidden="true" className="size-4" />
          Aparelho ocupado? Trocar por outro exercício
        </button>
      )}
    </section>
  )
}

function quando(iso: string): string {
  const r = dataRelativa(iso)
  if (r === 'hoje') return 'Hoje cedo'
  if (r === 'ontem') return 'Ontem'
  if (r.startsWith('há')) return r.charAt(0).toUpperCase() + r.slice(1)
  return `Em ${r}`
}

function juntar(lista: string[]): string {
  return lista.length <= 1 ? (lista[0] ?? '') : `${lista.slice(0, -1).join(', ')} e ${lista.at(-1)}`
}

// A progressão dupla como conselho: o que foi feito, o que tentar hoje e o que vem depois.
export function Dica({ item }: { item: ExercicioDaSessao }) {
  const p = item.progressao
  if (!p) return null
  const ex = item.exercicio
  const u = item.ultima_vez
  const reps = u ? juntar(u.series.map((s) => (s.reps === null ? '?' : String(s.reps)))) : ''
  let texto: ReactNode
  if (p.acao === 'manter') {
    texto = (
      <>
        {u ? `${quando(u.data)} você fez ` : ''}
        {u && <strong>{reps}</strong>}
        {u ? ' com esse peso. Hoje tente chegar a ' : 'Tente chegar a '}
        <strong>{p.reps_alvo} em todas</strong>. Quando conseguir, o app sobe o peso para você.
      </>
    )
  } else {
    texto = (
      <>
        {u ? `${quando(u.data)} você fez o máximo em todas as séries. ` : 'Você chegou ao máximo em todas as séries. '}
        Hoje suba {p.carga_kg !== null ? <>para <strong>{formatarCarga(p.carga_kg, ex)}</strong></> : 'o peso'} e mire{' '}
        <strong>{p.reps_alvo} repetições</strong>.
      </>
    )
  }
  return (
    <p className="flex gap-3 rounded-2xl border border-[color-mix(in_srgb,var(--color-disciplina)_40%,transparent)] bg-[color-mix(in_srgb,var(--color-disciplina)_12%,var(--color-surface))] p-4 text-sm">
      <Lightbulb aria-hidden="true" className="size-5 shrink-0 text-disciplina" />
      <span>{texto}</span>
    </p>
  )
}

// "Última vez": as séries do mesmo exercício no treino anterior.
export function UltimaVez({ item }: { item: ExercicioDaSessao }) {
  const u = item.ultima_vez
  const ex = item.exercicio
  const onde = ondeVaiACarga(ex)
  return (
    <div className="rounded-2xl border border-border bg-surface p-4">
      <p className="mb-1 flex items-center gap-2 text-xs font-semibold tracking-wider text-text-muted uppercase">
        <History aria-hidden="true" className="size-4" />
        Última vez{u && <span>· {dataRelativa(u.data)}</span>}
      </p>
      {u ? (
        <>
          <ol>
            {u.series.map((s, i) => (
              <li key={i} className="flex justify-between border-t border-border py-2 text-sm first:border-t-0">
                <span className="text-text-muted">Série {s.numero}</span>
                <span className="numero">{resumirSerie(s, ex)}</span>
              </li>
            ))}
          </ol>
          {ex.unidade_carga === 'kg' && (
            <p className="text-xs text-text-muted">{onde ? `kg ${onde} × ` : 'kg × '}{ex.unidade_reps === 'segundos' ? 'segundos' : 'repetições'}</p>
          )}
        </>
      ) : (
        <p className="text-sm text-text-muted">Primeira vez deste exercício.</p>
      )}
    </div>
  )
}
