import { AlertTriangle, Gauge, RefreshCw, Sparkles, Star } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router'
import { Cartao } from '../components/ui/Cartao'
import { ia } from '../ia/api'
import type { RevisaoSemanalIA } from '../ia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { progresso } from './api'
import type { Analise, DiaDoMapa } from './tipos'

export function PainelAnalise() {
  const [dados, setDados] = useState<Analise | null>(null)
  const [erro, setErro] = useState('')
  const [revisao, setRevisao] = useState<RevisaoSemanalIA | null>(null)
  const [carregandoIA, setCarregandoIA] = useState(false)
  const [erroIA, setErroIA] = useState('')

  useEffect(() => {
    progresso
      .analise()
      .then(setDados)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  async function carregarRevisao(forcar = false) {
    setErroIA('')
    setCarregandoIA(true)
    try {
      setRevisao(await ia.analiseSemanal(forcar))
    } catch (e) {
      setErroIA(mensagemDeErro(e))
    } finally {
      setCarregandoIA(false)
    }
  }

  if (erro) {
    return <p role="alert" className="text-sm text-danger">{erro}</p>
  }
  if (!dados) {
    return <p className="text-sm text-text-muted">Carregando análise…</p>
  }

  return (
    <div className="space-y-4">
      {/* Resumo da semana */}
      <div className="grid grid-cols-3 gap-2 md:gap-4">
        <Cartao>
          <span className="numero block font-display text-2xl font-bold text-xp md:text-3xl">
            {dados.semana.treinos}/{dados.semana.meta}
          </span>
          <span className="text-xs text-text-muted md:text-sm">treinos na semana</span>
        </Cartao>
        <Cartao>
          <span className="numero block font-display text-2xl font-bold md:text-3xl">{dados.semana.series_validas}</span>
          <span className="text-xs text-text-muted md:text-sm">séries válidas</span>
        </Cartao>
        <Cartao>
          <span className="numero block font-display text-2xl font-bold text-riqueza md:text-3xl">
            {dados.semana.volume_kg > 0 ? `${Math.round(dados.semana.volume_kg).toLocaleString('pt-BR')} kg` : '—'}
          </span>
          <span className="text-xs text-text-muted md:text-sm">tonelagem da semana</span>
        </Cartao>
      </div>

      {dados.excessos && dados.excessos.length > 0 && (
        <Cartao className="space-y-2">
          <h2 className="flex items-center gap-2 font-display text-lg font-bold">
            <Gauge aria-hidden="true" className="size-4 text-forca" />
            Músculo com séries demais
          </h2>
          <ul className="space-y-2 text-sm">
            {dados.excessos.map((e) => (
              <li key={e.musculo}>
                <strong className="inline-block first-letter:uppercase">{e.musculo}</strong>: {e.texto}
              </li>
            ))}
          </ul>
          <p className="text-xs text-text-muted">Quando o exercício usa o músculo só de ajuda, cada série conta meia.</p>
        </Cartao>
      )}

      {/* Revisão semanal por IA (em cache por semana) */}
      <Cartao className="space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Sparkles aria-hidden="true" className="size-4 text-xp" />
            <h2 className="font-display text-lg font-bold">Revisão semanal do treinador</h2>
          </div>
          <button
            type="button"
            disabled={carregandoIA}
            onClick={() => void carregarRevisao(Boolean(revisao))}
            className="inline-flex items-center gap-1.5 rounded-xl border border-border bg-surface-2 px-3 py-1.5 text-xs font-semibold text-text hover:border-xp disabled:opacity-60"
          >
            <RefreshCw aria-hidden="true" className={`size-3.5 ${carregandoIA ? 'animate-spin' : ''}`} />
            {carregandoIA ? 'Analisando…' : revisao ? 'Atualizar revisão' : 'Gerar revisão da semana'}
          </button>
        </div>

        {erroIA && <p className="text-xs text-danger">{erroIA}</p>}

        {revisao ? (
          <div className="space-y-3 text-sm">
            <p className="font-semibold text-text">{revisao.destaque}</p>
            <div className="grid gap-3 md:grid-cols-2">
              {revisao.pontos_fortes.length > 0 && (
                <div className="rounded-xl border border-border bg-surface-2 p-3 space-y-1">
                  <p className="text-xs font-semibold uppercase tracking-wider text-riqueza">Pontos fortes</p>
                  <ul className="list-disc pl-4 space-y-1 text-xs text-text-muted">
                    {revisao.pontos_fortes.map((p, i) => (
                      <li key={i}>{p}</li>
                    ))}
                  </ul>
                </div>
              )}
              {revisao.ajustes.length > 0 && (
                <div className="rounded-xl border border-border bg-surface-2 p-3 space-y-1">
                  <p className="text-xs font-semibold uppercase tracking-wider text-forca">Ajustes sugeridos</p>
                  <ul className="list-disc pl-4 space-y-1 text-xs text-text-muted">
                    {revisao.ajustes.map((a, i) => (
                      <li key={i}>{a}</li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
            <p className="rounded-xl border border-xp/40 bg-surface-2 px-3 py-2 text-xs text-text">
              <strong className="text-xp">Próximo passo:</strong> {revisao.proximo_passo}
            </p>
            <p className="text-[11px] text-text-muted">
              Fonte: {revisao.provedor} {revisao.em_cache ? '· em cache desta semana' : '· gerado agora'}
            </p>
          </div>
        ) : (
          <p className="text-xs text-text-muted">
            Cruza volume semanal, platôs com RIR e suas notas recentes para sugerir ajustes práticos (salva em cache para economizar cota gratuita).
          </p>
        )}
      </Cartao>

      <div className="grid gap-4 lg:grid-cols-2">
        {/* Volume semanal por grupo muscular */}
        <Cartao className="space-y-3">
          <div>
            <h2 className="font-display text-lg font-bold">Volume semanal por grupo</h2>
            <p className="text-xs text-text-muted">Séries válidas da semana (aquecimento fora) vs previsto no plano ativo</p>
          </div>
          {dados.volume.length === 0 ? (
            <p className="text-sm text-text-muted">Nenhuma série válida registrada nesta semana ou na anterior.</p>
          ) : (
            <ul className="space-y-2.5">
              {dados.volume.map((v) => {
                const alvo = Math.max(v.previsto_no_plano, v.series, 1)
                const pct = Math.min(100, Math.round((v.series / alvo) * 100))
                const diff = v.series - v.series_semana_anterior
                return (
                  <li key={v.grupo} className="space-y-1">
                    <div className="flex items-center justify-between gap-2 text-xs">
                      <span className="inline-flex items-center gap-1 font-semibold text-text">
                        {v.prioridade && <Star aria-hidden="true" className="size-3.5 text-xp" />}
                        {v.grupo}
                      </span>
                      <span className="numero text-text-muted">
                        <strong className="text-text">{v.series}</strong>
                        {v.previsto_no_plano > 0 ? `/${v.previsto_no_plano} séries` : ' séries'}
                        {diff !== 0 && (
                          <span className={diff > 0 ? ' text-riqueza' : ' text-forca'}>
                            {' '}({diff > 0 ? `+${diff}` : diff} vs sem. ant.)
                          </span>
                        )}
                      </span>
                    </div>
                    <div className="h-2 overflow-hidden rounded-full bg-surface-2">
                      <div
                        className={`h-full rounded-full ${
                          v.previsto_no_plano > 0 && v.series >= v.previsto_no_plano ? 'bg-riqueza' : 'bg-xp'
                        }`}
                        style={{ width: `${pct}%` }}
                      />
                    </div>
                  </li>
                )
              })}
            </ul>
          )}
        </Cartao>

        {/* Detector de platôs com RIR */}
        <Cartao className="space-y-3">
          <div>
            <h2 className="font-display text-lg font-bold">Detector de platôs (60 dias)</h2>
            <p className="text-xs text-text-muted">Exercícios sem avanço de 1RM estimado ou reps nas últimas 3 sessões</p>
          </div>
          {dados.platos.length === 0 ? (
            <p className="text-sm text-text-muted">Nenhum platô detectado — seus exercícios seguem progredindo bem.</p>
          ) : (
            <ul className="space-y-2.5">
              {dados.platos.map((p) => (
                <li key={p.exercicio_id} className="rounded-xl border border-forca/35 bg-surface-2 p-3 space-y-1.5">
                  <div className="flex items-center justify-between gap-2">
                    <Link
                      to={`/progresso/${p.exercicio_id}`}
                      className="inline-flex items-center gap-1.5 text-sm font-semibold text-text hover:text-xp"
                    >
                      <AlertTriangle aria-hidden="true" className="size-4 text-forca" />
                      {p.exercicio}
                    </Link>
                    <span className="numero text-xs text-text-muted">
                      {p.rir_medio !== null ? `RIR médio ${p.rir_medio}` : 'Sem RIR'}
                    </span>
                  </div>
                  <p className="text-xs text-text-muted">{p.sugestao}</p>
                </li>
              ))}
            </ul>
          )}
        </Cartao>
      </div>

      {/* Mapa anual de constância (52 semanas) */}
      <MapaConsistencia inicio={dados.mapa.inicio} fim={dados.mapa.fim} dias={dados.mapa.dias} />
    </div>
  )
}

function MapaConsistencia({ inicio, fim, dias }: { inicio: string; fim: string; dias: DiaDoMapa[] }) {
  const grade = useMemo(() => {
    const porData = new Map(dias.map((d) => [d.data, d]))
    const ini = new Date(`${inicio}T12:00:00`)
    const end = new Date(`${fim}T12:00:00`)
    const semanas: { data: string; info?: DiaDoMapa }[][] = []
    let semanaAtual: { data: string; info?: DiaDoMapa }[] = []

    const cur = new Date(ini)
    while (cur <= end) {
      const iso = cur.toISOString().slice(0, 10)
      semanaAtual.push({ data: iso, info: porData.get(iso) })
      if (semanaAtual.length === 7) {
        semanas.push(semanaAtual)
        semanaAtual = []
      }
      cur.setDate(cur.getDate() + 1)
    }
    if (semanaAtual.length > 0) semanas.push(semanaAtual)
    return semanas
  }, [inicio, fim, dias])

  function classeDia(d?: DiaDoMapa): string {
    if (!d) return 'bg-surface-2'
    if (d.treinos > 0 && d.series >= 15) return 'bg-xp'
    if (d.treinos > 0) return 'bg-[color-mix(in_srgb,var(--color-xp)_65%,var(--color-surface))]'
    if (d.cardio_min > 0) return 'bg-disciplina'
    if (d.descanso) return 'bg-[color-mix(in_srgb,var(--color-text-muted)_35%,transparent)]'
    return 'bg-surface-2'
  }

  return (
    <Cartao className="space-y-3">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <div>
          <h2 className="font-display text-lg font-bold">Mapa anual de constância</h2>
          <p className="text-xs text-text-muted">Últimas 52 semanas ({inicio} até {fim})</p>
        </div>
        <div className="flex items-center gap-3 text-[11px] text-text-muted">
          <span className="inline-flex items-center gap-1">
            <span className="size-2.5 rounded-xs bg-xp" /> Treino
          </span>
          <span className="inline-flex items-center gap-1">
            <span className="size-2.5 rounded-xs bg-disciplina" /> Cardio
          </span>
          <span className="inline-flex items-center gap-1">
            <span className="size-2.5 rounded-xs bg-[color-mix(in_srgb,var(--color-text-muted)_35%,transparent)]" /> Descanso
          </span>
        </div>
      </div>

      <div className="overflow-x-auto pb-1">
        <div className="inline-flex gap-1" role="img" aria-label="Mapa anual de treinos nas últimas 52 semanas">
          {grade.map((sem, si) => (
            <div key={si} className="flex flex-col gap-1">
              {sem.map((cel) => (
                <span
                  key={cel.data}
                  title={
                    cel.info
                      ? `${cel.data}: ${cel.info.treinos} treino(s), ${cel.info.series} séries${cel.info.cardio_min ? `, ${cel.info.cardio_min} min cardio` : ''}`
                      : cel.data
                  }
                  className={`size-2.5 rounded-[3px] sm:size-3 ${classeDia(cel.info)}`}
                />
              ))}
            </div>
          ))}
        </div>
      </div>
    </Cartao>
  )
}
