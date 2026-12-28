import { ArrowRight, BookOpen, History, Info, Lightbulb, Merge, Pencil, Plus, Replace, Scissors, SkipForward, StickyNote, TrendingUp, Undo2, WifiOff } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { CheckDesenhado } from '../components/movimento/BotaoAcao'
import { botao, botaoSecundario } from '../components/ui/classes'
import type { SerieNaFila } from './filaOffline'
import { FormSerie } from './FormSerie'
import { Observacao } from './Observacao'
import { dataRelativa, descreverSerie, formatarCarga, formatarDescanso, formatarMeta, ondeVaiACarga, resumirSerie } from './formato'
import { ReferenciaExercicio } from './ReferenciaExercicio'
import { AvisoDeExcesso } from './TreinoDoDia'
import { pesoEhMetaDoPlano, semPesoNoHistorico, sugerir } from './sugestao'
import type { Exercicio, ExercicioDaSessao, Serie, ValoresSerie } from './tipos'

// O exercício em foco: o que fazer (em uma frase), as séries feitas e a próxima.
export function ExercicioAtual({
  item,
  ocupado,
  seriesOffline = [],
  proximoPendente = null,
  aoRegistrar,
  aoCorrigir,
  aoApagar,
  aoTrocar,
  aoTrocarPor,
  aoPular,
  aoDesfazerPulo,
  aoDecidirExcesso,
  aoObservar,
  aoJuntar,
  aoAtualizarExercicio,
}: {
  item: ExercicioDaSessao
  ocupado: boolean
  seriesOffline?: SerieNaFila[]
  proximoPendente?: { nome: string; ir: () => void } | null
  aoRegistrar: (v: ValoresSerie) => Promise<boolean>
  aoCorrigir: (serie: Serie, v: ValoresSerie) => Promise<boolean>
  aoApagar: (serie: Serie) => void
  aoTrocar: () => void
  aoTrocarPor?: (exercicioId: number) => void
  aoPular: () => void
  aoDesfazerPulo: () => void
  // Resposta à sugestão de deixar este exercício de fora por excesso.
  aoDecidirExcesso: (tirar: boolean) => void
  // Texto vazio apaga a observação.
  aoObservar: (texto: string) => Promise<boolean>
  // Sem o outro exercício, abre a lista para escolher.
  aoJuntar: (outro?: Exercicio) => void
  aoAtualizarExercicio?: (ex: Exercicio) => void
}) {
  const [corrigindo, setCorrigindo] = useState<Serie | null>(null)
  const [verReferencia, setVerReferencia] = useState(false)
  const [querSerieExtra, setQuerSerieExtra] = useState(false)
  // Número da série que acabou de ser salva: o formulário seguinte nasce mostrando "salva".
  const [salvaAgora, setSalvaAgora] = useState<number | null>(null)
  const ex = item.exercicio
  const ultima = item.series.at(-1)
  const alvo = item.alvo
  const p = item.progressao
  // Subir sem incremento cadastrado: o app sabe o peso anterior, não o próximo do aparelho.
  const subirSemPeso = p?.acao === 'subir' && p.carga_kg === null
  const carga = formatarCarga(p ? (p.carga_kg ?? p.carga_anterior_kg) : (alvo?.carga_kg ?? null), ex)
  const metaDoPlano = pesoEhMetaDoPlano(item)
  const validasFeitas = item.series.filter((s) => !s.aquecimento).length
  const offlineValidas = seriesOffline.filter((s) => !s.valores.aquecimento).length
  const totalValidas = validasFeitas + offlineValidas
  const proxima = item.series.length + seriesOffline.length + 1
  const pulado = item.pulado ?? null
  const metaCumprida = alvo !== null && totalValidas >= alvo.series
  // Some depois da primeira resposta: quem já respondeu hoje sabe o que fazer nas próximas.
  const parado = !pulado && totalValidas < (alvo?.series ?? 1) ? item.parado : undefined
  const perguntarSobra = parado?.causa === 'sem_sobra'
  const jaRespondeu = item.series.some((s) => s.rir != null)
  // A regulagem já aparece junto da meta, no topo.
  const lembrete = item.memorias?.find((m) => m.tipo !== 'regulagem')
  const pendentes = Math.max(0, (alvo?.series ?? 0) - totalValidas - 1)

  return (
    <section aria-label={ex.nome} className="flex flex-col gap-4 rounded-2xl border border-border bg-surface p-5 lg:p-6">
      <header className="space-y-1.5">
        <div className="flex items-start justify-between gap-2">
          <div>
            <h2 className="font-display text-2xl font-bold tracking-wide lg:text-3xl">{ex.nome}</h2>
            {item.reposicao && <p className="text-sm font-semibold text-xp">Ficou faltando em outro treino da semana</p>}
            {item.leve && <p className="text-sm font-semibold text-xp">Mais leve hoje: menos séries e o peso da última vez</p>}
            {item.substituiu && <p className="text-sm text-text-muted">no lugar de {item.substituiu.nome}</p>}
          </div>
          <button
            type="button"
            onClick={() => setVerReferencia((v) => !v)}
            className="inline-flex shrink-0 items-center gap-1.5 rounded-xl border border-border bg-surface-2 px-3 py-1.5 text-xs font-semibold text-text hover:border-xp"
          >
            <BookOpen aria-hidden="true" className="size-3.5 text-xp" />
            {verReferencia ? 'Fechar guia' : 'Execução'}
          </button>
        </div>

        {alvo && (
          <p className="text-base sm:text-lg">
            Faça <strong>{formatarMeta(alvo, ex, true)}</strong>
            {carga && !metaDoPlano && (
              <>
                {' '}
                com {subirSemPeso && 'mais de '}
                <strong>{carga}</strong>
              </>
            )}
            .
            {carga && metaDoPlano && (
              <>
                {' '}
                Meta do plano: <strong>{carga}</strong>.
              </>
            )}
          </p>
        )}
        {(alvo?.notas || alvo?.descanso_s || ex.notas_setup) && (
          <p className="text-xs sm:text-sm text-text-muted">
            {[
              ex.notas_setup ? `Regulagem: ${ex.notas_setup}.` : null,
              alvo?.notas,
              alvo?.descanso_s ? `Descanso de ${formatarDescanso(alvo.descanso_s)}.` : null,
            ]
              .filter(Boolean)
              .join(' ')}
          </p>
        )}
      </header>

      {item.tirar && !pulado && (
        <div className="flex gap-3 rounded-xl border border-xp/40 bg-surface-2 p-3 text-sm">
          <Scissors aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
          <div className="flex min-w-0 flex-col gap-2">
            <p>
              <strong>Pode deixar este de fora hoje.</strong> <span className="text-text-muted">{item.tirar.porque}</span>
            </p>
            <div className="flex flex-wrap gap-x-5 gap-y-1">
              <button type="button" disabled={ocupado} onClick={() => aoDecidirExcesso(true)} className="py-1 font-semibold text-xp">
                Tirar de hoje
              </button>
              <button type="button" disabled={ocupado} onClick={() => aoDecidirExcesso(false)} className="py-1 font-semibold text-text-muted">
                Fazer mesmo assim
              </button>
            </div>
          </div>
        </div>
      )}
      {item.excesso && <AvisoDeExcesso excesso={item.excesso} />}

      {verReferencia && (
        <>
          <ReferenciaExercicio
            exercicio={ex}
            aoAtualizar={aoAtualizarExercicio}
            aoFechar={() => setVerReferencia(false)}
          />
          <button type="button" onClick={() => aoJuntar()} className="flex items-center gap-2 self-start text-sm font-semibold text-text-muted">
            <Merge aria-hidden="true" className="size-4" />
            Está repetido com outro nome? Juntar
          </button>
        </>
      )}

      {lembrete && (
        <div className="flex items-start gap-2 rounded-xl border border-xp/40 bg-surface-2 px-3 py-2 text-xs">
          <StickyNote aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
          <div className="min-w-0 space-y-0.5">
            <p className="font-semibold text-text">{quando(lembrete.data)} você anotou</p>
            <p className="break-words whitespace-pre-line text-text-muted">{lembrete.texto}</p>
          </div>
        </div>
      )}

      {parado && !(perguntarSobra && jaRespondeu) && (
        <div className="flex gap-3 rounded-xl border border-xp/60 bg-surface-2 p-3 text-sm">
          <TrendingUp aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
          <p>
            <strong>Este exercício parou de evoluir.</strong>{' '}
            {perguntarSobra
              ? 'Hoje, no fim de cada série, toque em quantas repetições ainda dariam para fazer. Zero é quando não saía mais nenhuma.'
              : parado.sugestao}
          </p>
        </div>
      )}

      {!pulado && item.series.length === 0 && semPesoNoHistorico(item) && (metaDoPlano || item.parecido) && (
        <SemHistorico item={item} carga={metaDoPlano ? carga : null} ocupado={ocupado} aoTrocarPor={aoTrocarPor} aoJuntar={aoJuntar} />
      )}

      {/* No celular, Dica e Última vez ficam compactas/colapsáveis para o formulário caber sem rolagem */}
      {(item.progressao || item.ultima_vez) && (
        <details className="rounded-xl border border-border bg-surface-2 px-3 py-2 text-sm lg:hidden">
          <summary className="cursor-pointer list-none font-medium text-text flex items-center justify-between gap-2">
            <span className="truncate">
              {item.progressao
                ? item.progressao.acao === 'subir'
                  ? `Dica: subir ${item.progressao.carga_kg !== null ? `para ${formatarCarga(item.progressao.carga_kg, ex)}` : 'carga'} (${item.progressao.reps_alvo} reps)`
                  : `Dica: mirar ${item.progressao.reps_alvo} reps em todas`
                : item.ultima_vez
                  ? `Última vez (${dataRelativa(item.ultima_vez.data)}): ${item.ultima_vez.series.length} séries`
                  : 'Ver última vez'}
            </span>
            <span className="shrink-0 text-xs text-text-muted underline">Detalhes</span>
          </summary>
          <div className="mt-3 flex flex-col gap-3">
            <Dica item={item} />
            <UltimaVez item={item} />
          </div>
        </details>
      )}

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
                <span
                  aria-hidden="true"
                  className={`flex size-8 shrink-0 items-center justify-center rounded-lg ${
                    s.aquecimento ? 'bg-surface-2 text-forca border border-forca/40' : 'bg-riqueza text-bg'
                  }`}
                >
                  <CheckDesenhado className="size-4" />
                </span>
                <span className="flex-1">
                  <span className="flex items-center gap-2 font-semibold">
                    Série {s.numero}
                    {s.aquecimento && (
                      <span className="rounded-full bg-forca/15 px-2 py-0.5 text-[11px] font-semibold text-forca">
                        Aquecimento
                      </span>
                    )}
                  </span>
                  <span className="text-sm text-text-muted">{descreverSerie(s, ex)}</span>
                </span>
                <Pencil aria-hidden="true" className="size-4 text-text-muted" />
              </button>
            )}
          </li>
        ))}

        {seriesOffline.map((s, idx) => {
          const numero = item.series.length + idx + 1
          const serieLocal: Serie = {
            id: -1 - idx,
            numero,
            carga_kg: s.valores.carga_kg,
            reps: s.valores.reps,
            rir: s.valores.rir,
            aquecimento: s.valores.aquecimento,
          }
          return (
            <li key={s.id} className="entrar-linha flex items-center gap-3 border-t border-border py-3 first:border-t-0">
              <span aria-hidden="true" className="flex size-8 shrink-0 items-center justify-center rounded-lg border border-xp/50 bg-surface-2 text-xp">
                <WifiOff className="size-4" />
              </span>
              <span className="flex-1">
                <span className="flex flex-wrap items-center gap-2 font-semibold">
                  Série {numero}
                  <span className="rounded-full bg-xp/15 px-2 py-0.5 text-[11px] font-semibold text-xp">
                    Aguardando sinal
                  </span>
                  {s.valores.aquecimento && (
                    <span className="rounded-full bg-forca/15 px-2 py-0.5 text-[11px] font-semibold text-forca">
                      Aquecimento
                    </span>
                  )}
                </span>
                <span className="text-sm text-text-muted">{descreverSerie(serieLocal, ex)}</span>
              </span>
            </li>
          )
        })}

        {!corrigindo && !pulado && metaCumprida && !querSerieExtra && (
          <li className="border-t border-border py-3 first:border-t-0">
            <div className="flex flex-col gap-3 rounded-xl border border-riqueza/40 bg-surface-2 p-4">
              <div className="flex items-center gap-2.5">
                <span aria-hidden="true" className="flex size-7 shrink-0 items-center justify-center rounded-lg bg-riqueza text-bg">
                  <CheckDesenhado className="size-4" />
                </span>
                <p className="font-semibold">
                  Meta cumprida ({totalValidas} de {alvo.series} {alvo.series === 1 ? 'série' : 'séries'})
                </p>
              </div>
              <div className="flex flex-wrap gap-2">
                {proximoPendente && (
                  <button type="button" className={`${botao} flex-1`} onClick={proximoPendente.ir}>
                    Próximo: {proximoPendente.nome}
                    <ArrowRight aria-hidden="true" className="size-5" />
                  </button>
                )}
                <button
                  type="button"
                  className={`${botaoSecundario} ${proximoPendente ? '' : 'w-full'}`}
                  onClick={() => setQuerSerieExtra(true)}
                >
                  <Plus aria-hidden="true" className="size-4" />
                  Fazer série extra
                </button>
              </div>
            </div>
          </li>
        )}

        {!corrigindo && !pulado && (!metaCumprida || querSerieExtra) && (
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
              key={`nova-${item.id}-${item.series.length}-${seriesOffline.length}`}
              exercicio={ex}
              numero={proxima}
              sugestao={sugerir(item)}
              cargaDoPlano={metaDoPlano}
              perguntarSobra={perguntarSobra}
              ocupado={ocupado}
              acabouDeSalvar={salvaAgora === proxima - 1}
              aoEnviar={async (v) => {
                const numero = proxima
                const ok = await aoRegistrar(v)
                if (ok) {
                  setSalvaAgora(numero)
                  setQuerSerieExtra(false)
                }
                return ok
              }}
            />
          </li>
        )}

        {Array.from({ length: corrigindo || pulado ? 0 : pendentes }, (_, i) => (
          <li key={`falta-${i}`} className="flex items-center gap-3 border-t border-border py-3 text-text-muted">
            <span aria-hidden="true" className="numero flex size-8 items-center justify-center rounded-lg bg-surface-2 font-bold">
              {proxima + i + 1}
            </span>
            <span className="font-semibold">Série {proxima + i + 1}</span>
          </li>
        ))}
      </ol>

      <Observacao itemId={item.id} texto={item.observacao ?? null} ocupado={ocupado} aoSalvar={aoObservar} />

      {pulado ? (
        <div className="flex items-center gap-3 rounded-xl border border-border bg-surface-2 p-3 text-sm">
          <SkipForward aria-hidden="true" className="size-4 shrink-0 text-text-muted" />
          <p className="min-w-0 flex-1 break-words">
            {item.tirado ? (
              pulado
            ) : (
              <>
                <strong>{item.series.length > 0 ? 'Parou aqui' : 'Pulado'}</strong>: {pulado}
              </>
            )}
          </p>
          <button type="button" disabled={ocupado} onClick={aoDesfazerPulo} className="flex shrink-0 items-center gap-1.5 py-1 font-semibold text-xp">
            <Undo2 aria-hidden="true" className="size-4" />
            Vou fazer
          </button>
        </div>
      ) : (
        <div className="flex flex-col items-start gap-1">
          {item.series.length === 0 && (
            <button type="button" onClick={aoTrocar} className="flex items-center gap-2 py-1.5 text-left text-sm font-semibold text-text-muted">
              <Replace aria-hidden="true" className="size-4" />
              Aparelho ocupado? Trocar por outro exercício
            </button>
          )}
          {validasFeitas < (alvo?.series ?? 1) && (
            <button type="button" onClick={aoPular} className="flex items-center gap-2 py-1.5 text-sm font-semibold text-text-muted">
              <SkipForward aria-hidden="true" className="size-4" />
              {item.series.length > 0 ? 'Parar por aqui e dizer o motivo' : 'Pular este exercício'}
            </button>
          )}
        </div>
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

// Sem peso no histórico: diz que o número é só a meta do plano e mostra o que já foi feito num
// exercício parecido. Se for o mesmo aparelho com outro nome, um toque troca por ele.
function SemHistorico({
  item,
  carga,
  ocupado,
  aoTrocarPor,
  aoJuntar,
}: {
  item: ExercicioDaSessao
  carga: string | null
  ocupado: boolean
  aoTrocarPor?: (exercicioId: number) => void
  aoJuntar: (outro: Exercicio) => void
}) {
  const parecido = item.parecido
  return (
    <div className="flex gap-3 rounded-xl border border-border bg-surface-2 p-3 text-sm">
      <Info aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
      <div className="flex min-w-0 flex-col gap-2">
        <p>
          <strong>Você ainda não anotou peso neste exercício.</strong>
          {carga && ' O número abaixo é a meta do plano: troque pelo peso que usar.'}
        </p>
        {parecido && (
          <>
            <p className="text-text-muted">
              Parecido, {dataRelativa(parecido.ultima_vez.data)}: <strong className="text-text">{parecido.exercicio.nome}</strong>,{' '}
              {parecido.ultima_vez.series.filter((s) => !s.aquecimento).map((s) => resumirSerie(s, parecido.exercicio)).join(', ')}
              {parecido.exercicio.por_lado && ` (kg ${ondeVaiACarga(parecido.exercicio)})`}. O peso muda de um aparelho para outro.
            </p>
            {aoTrocarPor && (
              <button
                type="button"
                disabled={ocupado}
                onClick={() => aoTrocarPor(parecido.exercicio.id)}
                className="flex items-center gap-2 self-start py-1 text-left font-semibold text-xp"
              >
                <Replace aria-hidden="true" className="size-4 shrink-0" />
                Vou fazer esse: trocar
              </button>
            )}
            <button
              type="button"
              disabled={ocupado}
              onClick={() => aoJuntar(parecido.exercicio)}
              className="flex items-center gap-2 self-start py-1 text-left font-semibold text-xp"
            >
              <Merge aria-hidden="true" className="size-4 shrink-0" />
              É o mesmo aparelho: juntar
            </button>
          </>
        )}
      </div>
    </div>
  )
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
