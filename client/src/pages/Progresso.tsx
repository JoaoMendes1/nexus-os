import { ArrowUpRight, ChartLine, ChevronLeft, ChevronRight, Search, Trophy } from 'lucide-react'
import { IndicadorAtivo } from '../components/movimento/IndicadorAtivo'
import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { Link, useParams, useSearchParams } from 'react-router'
import { cargaNaMao, dataRelativa, descreverSerie, formatarNumero, formatarReps, ondeVaiACarga, resumirSerie } from '../academia/formato'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { campo } from '../components/ui/classes'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { progresso } from '../progresso/api'
import { GraficoProgresso, type Ponto } from '../progresso/GraficoProgresso'
import { CartaoEvolucaoGeral } from '../progresso/CartaoEvolucaoGeral'
import { formatarPct } from '../progresso/evolucao'
import { PainelAnalise } from '../progresso/PainelAnalise'
import type { EvolucaoGeral, ItemDoProgresso, ProgressoDoExercicio } from '../progresso/tipos'

const TODOS = 'Todos'
const SEM_GRUPO = 'Outros'

// Evolução geral no topo, exercícios por grupo muscular e, ao escolher um, o gráfico, as melhores
// marcas e os últimos treinos. No celular é uma coisa de cada vez; no notebook, lado a lado.
export function Progresso() {
  const { exercicio } = useParams()
  const escolhido = exercicio ? Number(exercicio) : null
  const [lista, setLista] = useState<ItemDoProgresso[] | null>(null)
  const [geral, setGeral] = useState<EvolucaoGeral | null>(null)
  const [erro, setErro] = useState(false)
  const [grupo, setGrupo] = useState(TODOS)
  const [busca, setBusca] = useState('')
  // Na URL, para o "voltar" de uma correção cair de novo na análise.
  const [parametros, setParametros] = useSearchParams()
  const visao = parametros.get('visao') === 'geral' ? 'analise' : 'exercicios'
  const setVisao = (v: 'exercicios' | 'analise') => setParametros(v === 'analise' ? { visao: 'geral' } : {}, { replace: true })

  useEffect(() => {
    progresso
      .lista()
      .then((r) => {
        setLista(r.exercicios)
        setGeral(r.geral)
      })
      .catch(() => setErro(true))
  }, [])

  const grupos = useMemo(() => {
    const conta = new Map<string, number>()
    for (const i of lista ?? []) {
      const g = i.exercicio.grupo ?? SEM_GRUPO
      conta.set(g, (conta.get(g) ?? 0) + 1)
    }
    return [TODOS, ...[...conta.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([g]) => g)]
  }, [lista])

  if (erro) return <Pagina><p role="alert">Não foi possível carregar o progresso.</p></Pagina>
  if (lista === null) return <Pagina><p className="text-text-muted">Carregando…</p></Pagina>
  if (lista.length === 0) {
    return (
      <Pagina>
        <EstadoVazio
          Icone={ChartLine}
          titulo="Sem histórico ainda"
          texto="Os gráficos por exercício e os recordes aparecem depois dos primeiros treinos concluídos."
        />
      </Pagina>
    )
  }

  const termo = busca.trim().toLowerCase()
  const visiveis = lista.filter((i) => {
    if (grupo !== TODOS && (i.exercicio.grupo ?? SEM_GRUPO) !== grupo) return false
    if (termo && !i.exercicio.nome.toLowerCase().includes(termo)) return false
    return true
  })
  // No notebook, sem escolha, o detalhe mostra o primeiro da lista: a tela nunca fica vazia.
  const detalhe = escolhido ?? visiveis[0]?.exercicio.id ?? null
  const mostrandoAnalise = visao === 'analise' && !escolhido

  return (
    <Pagina
      acao={
        !escolhido && (
          <div role="tablist" aria-label="Visão do progresso" className="flex w-full rounded-xl border border-border bg-surface p-1 sm:w-auto">
            <button
              type="button"
              role="tab"
              aria-selected={visao === 'exercicios'}
              onClick={() => setVisao('exercicios')}
              className={`flex-1 rounded-lg px-3 py-2 text-sm font-semibold whitespace-nowrap sm:flex-none ${
                visao === 'exercicios' ? 'bg-xp text-bg' : 'text-text-muted hover:text-text'
              }`}
            >
              Por exercício
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={visao === 'analise'}
              onClick={() => setVisao('analise')}
              className={`flex-1 rounded-lg px-3 py-2 text-sm font-semibold whitespace-nowrap sm:flex-none ${
                visao === 'analise' ? 'bg-xp text-bg' : 'text-text-muted hover:text-text'
              }`}
            >
              Análise geral
            </button>
          </div>
        )
      }
    >
      {mostrandoAnalise ? (
        <PainelAnalise exercicios={lista.map((i) => i.exercicio)} />
      ) : (
        <>
          {geral && (
            <div className={`mb-4 ${escolhido ? 'hidden lg:block' : ''}`}>
              <CartaoEvolucaoGeral geral={geral} lista={lista} />
            </div>
          )}

          <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,26rem)_minmax(0,1fr)]">
            <nav aria-label="Exercícios" className={`rounded-2xl border border-border bg-surface p-3 ${escolhido ? 'hidden lg:block' : ''}`}>
              <div className="relative mb-2.5">
                <Search aria-hidden="true" className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-text-muted" />
                <input
                  type="search"
                  value={busca}
                  onChange={(e) => setBusca(e.target.value)}
                  placeholder="Buscar exercício"
                  aria-label="Buscar exercício"
                  className={`${campo} w-full py-2 pl-9 text-sm`}
                />
              </div>
              <div role="group" aria-label="Grupo muscular" className="mb-2 flex flex-wrap gap-1.5">
                {grupos.map((g) => (
                  <button
                    key={g}
                    type="button"
                    aria-pressed={g === grupo}
                    onClick={() => setGrupo(g)}
                    className={`relative rounded-full border px-3 py-1.5 text-sm ${
                      g === grupo ? 'border-xp font-semibold text-bg' : 'border-border bg-surface-2'
                    }`}
                  >
                    {g === grupo && <IndicadorAtivo grupo="grupo-muscular" className="-m-px rounded-full bg-xp" />}
                    <span className="relative">{g}</span>
                  </button>
                ))}
              </div>
              {visiveis.length === 0 ? (
                <p className="px-2 py-4 text-sm text-text-muted">Nenhum exercício encontrado.</p>
              ) : (
                <ul className="flex flex-col">
                  {visiveis.map((item) => (
                    <li key={item.exercicio.id} className="border-t border-border first:border-t-0">
                      <ItemDaLista item={item} ativo={item.exercicio.id === detalhe} />
                    </li>
                  ))}
                </ul>
              )}
            </nav>
            {detalhe !== null && (
              <div className={escolhido ? 'lg:sticky lg:top-6' : 'hidden lg:sticky lg:top-6 lg:block'}>
                <Detalhe key={detalhe} id={detalhe} />
              </div>
            )}
          </div>
        </>
      )}
    </Pagina>
  )
}

function Pagina({ children, acao }: { children: ReactNode; acao?: ReactNode }) {
  return (
    <>
      <CabecalhoPagina titulo="Progresso" subtitulo="Sua evolução geral e em cada exercício" acao={acao} />
      {children}
    </>
  )
}

function Evolucao({ pct }: { pct: number }) {
  const v = Math.round(pct)
  return (
    <span className={`numero flex items-center gap-0.5 font-semibold whitespace-nowrap ${v > 0 ? 'text-riqueza' : 'text-text-muted'}`}>
      {v > 0 && <ArrowUpRight aria-hidden="true" className="size-4" />}
      {formatarPct(pct)}
    </span>
  )
}

function ItemDaLista({ item, ativo }: { item: ItemDoProgresso; ativo: boolean }) {
  const ex = item.exercicio
  return (
    <Link
      to={`/progresso/${ex.id}`}
      aria-current={ativo ? 'page' : undefined}
      className={`flex items-center gap-3 rounded-xl px-3 py-3 ${ativo ? 'lg:bg-[color-mix(in_srgb,var(--color-xp)_12%,transparent)]' : ''}`}
    >
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="font-semibold">{ex.nome}</span>
        <span className="text-sm text-text-muted">Melhor: {descreverSerie(item.melhor, ex)}</span>
        <span className="text-xs text-text-muted">
          {item.treinos === 1 ? '1 treino' : `${item.treinos} treinos`} · último {dataRelativa(item.ultima_vez)}
        </span>
      </span>
      {item.evolucao_pct !== null ? (
        <Evolucao pct={item.evolucao_pct} />
      ) : (
        <span className="text-sm text-text-muted">{item.treinos === 1 ? 'só 1 treino' : '—'}</span>
      )}
      <ChevronRight aria-hidden="true" className="size-4 shrink-0 text-text-muted lg:hidden" />
    </Link>
  )
}

type MetricaGrafico = 'evolucao' | 'carga' | 'volume'
type PeriodoGrafico = '30d' | '90d' | '1a' | 'tudo'

function Detalhe({ id }: { id: number }) {
  const [dados, setDados] = useState<ProgressoDoExercicio | null>(null)
  const [erro, setErro] = useState(false)
  const [metrica, setMetrica] = useState<MetricaGrafico>('evolucao')
  const [periodo, setPeriodo] = useState<PeriodoGrafico>('tudo')

  useEffect(() => {
    progresso
      .exercicio(id)
      .then(setDados)
      .catch(() => setErro(true))
  }, [id])

  const voltar = (
    <Link to="/progresso" className="flex items-center gap-1 text-sm text-text-muted lg:hidden">
      <ChevronLeft aria-hidden="true" className="size-4" /> Todos os exercícios
    </Link>
  )
  if (erro) return <div className="flex flex-col gap-3">{voltar}<p role="alert">Exercício não encontrado.</p></div>
  if (!dados) return <div className="flex flex-col gap-3">{voltar}<p className="text-text-muted">Carregando…</p></div>

  const ex = dados.exercicio
  const onde = ondeVaiACarga(ex)
  const pesoDoCorpo = ex.unidade_carga === 'peso_corporal' || dados.treinos.every((t) => t.melhor.carga_kg === null)
  // Sem carga não há peso nem volume a mostrar: sobra a evolução, que aí conta as reps.
  const metricaAtiva: MetricaGrafico = pesoDoCorpo ? 'evolucao' : metrica
  const medidos = dados.treinos.flatMap((t) => (t.evolucao ? [t.evolucao] : []))
  const primeira = medidos[0]
  const ultima = medidos[medidos.length - 1]

  const pontos = pontosDoGrafico({ ...dados, treinos: filtrarPeriodo(dados.treinos, periodo) }, metricaAtiva)
  const subtituloMetrica =
    metricaAtiva === 'volume'
      ? 'Volume total por treino (séries válidas × reps × carga total)'
      : metricaAtiva === 'carga'
        ? `Maior peso por treino${onde ? `, ${onde}` : ''}`
        : pesoDoCorpo
          ? `Sua melhor série em cada treino, em ${ex.unidade_reps === 'segundos' ? 'segundos' : 'repetições'}`
          : `Sua melhor série em cada treino: peso${onde ? ` ${onde}` : ''} × ${ex.unidade_reps === 'segundos' ? 'segundos' : 'repetições'}`
  const unidadeGrafico = metricaAtiva === 'evolucao' ? '%' : metricaAtiva === 'volume' ? 'kg vol.' : onde ? `kg ${onde}` : 'kg'

  return (
    <section aria-labelledby="titulo-exercicio" className="flex min-w-0 flex-col gap-4">
      {voltar}
      {dados.treinos.length === 0 ? (
        <>
          <h2 id="titulo-exercicio" className="font-display text-2xl font-bold">{ex.nome}</h2>
          <p className="text-text-muted">Este exercício ainda não tem treino concluído.</p>
        </>
      ) : (
        <>
          <Cartao>
            <div className="mb-3 flex flex-wrap items-start gap-2">
              <div className="min-w-0 flex-1">
                <h2 id="titulo-exercicio" className="font-display text-2xl font-bold">
                  {ex.nome}
                </h2>
                <p className="text-sm text-text-muted">{subtituloMetrica}</p>
              </div>
              {medidos.length > 1 && (
                <span className="text-xl">
                  <Evolucao pct={ultima.pct} />
                </span>
              )}
            </div>
            {medidos.length > 1 && (
              <p className="mb-3 text-sm">
                De <strong>{resumirSerie(primeira.serie, ex)}</strong> para{' '}
                <strong>{resumirSerie(ultima.serie, ex)}</strong>
              </p>
            )}

            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
              {!pesoDoCorpo && (
                <div className="inline-flex rounded-xl border border-border bg-surface-2 p-0.5 text-xs">
                  {(
                    [
                      ['evolucao', 'Evolução'],
                      ['carga', 'Maior peso'],
                      ['volume', 'Volume'],
                    ] as const
                  ).map(([chave, rotulo]) => (
                    <button
                      key={chave}
                      type="button"
                      aria-pressed={metricaAtiva === chave}
                      onClick={() => setMetrica(chave)}
                      className={`rounded-lg px-2.5 py-1 font-semibold ${
                        metricaAtiva === chave ? 'bg-xp text-bg' : 'text-text-muted hover:text-text'
                      }`}
                    >
                      {rotulo}
                    </button>
                  ))}
                </div>
              )}

              <div className="inline-flex rounded-xl border border-border bg-surface-2 p-0.5 text-xs">
                {(
                  [
                    ['30d', '30d'],
                    ['90d', '90d'],
                    ['1a', '1 ano'],
                    ['tudo', 'Tudo'],
                  ] as const
                ).map(([chave, rotulo]) => (
                  <button
                    key={chave}
                    type="button"
                    aria-pressed={periodo === chave}
                    onClick={() => setPeriodo(chave)}
                    className={`rounded-lg px-2 py-1 font-semibold ${
                      periodo === chave ? 'bg-text text-bg' : 'text-text-muted hover:text-text'
                    }`}
                  >
                    {rotulo}
                  </button>
                ))}
              </div>
            </div>

            {pontos.length < 2 ? (
              <p className="text-sm text-text-muted">O gráfico aparece a partir do segundo treino neste período.</p>
            ) : (
              <GraficoProgresso
                pontos={pontos}
                unidade={unidadeGrafico}
                formatar={metricaAtiva === 'evolucao' ? formatarPct : undefined}
              />
            )}
          </Cartao>
          <div className="grid gap-4 xl:grid-cols-2">
            <Recordes dados={dados} />
            <Historico dados={dados} />
          </div>
        </>
      )}
    </section>
  )
}

function filtrarPeriodo(treinos: ProgressoDoExercicio['treinos'], periodo: PeriodoGrafico) {
  if (periodo === 'tudo' || treinos.length === 0) return treinos
  const dias = periodo === '30d' ? 30 : periodo === '90d' ? 90 : 365
  const limite = new Date()
  limite.setDate(limite.getDate() - dias)
  const corte = limite.toISOString().slice(0, 10)
  return treinos.filter((t) => t.data >= corte)
}

function pontosDoGrafico(dados: ProgressoDoExercicio, metrica: MetricaGrafico): Ponto[] {
  const ex = dados.exercicio
  return dados.treinos.flatMap((t): Ponto[] => {
    const comum = { data: t.data, detalhe: resumirSerie(t.melhor, ex), recorde: t.recorde !== null }
    if (metrica === 'evolucao') {
      if (!t.evolucao) return []
      const { pct, serie } = t.evolucao
      const reps = formatarNumero(serie.reps)
      const rotulo = serie.carga_kg === null ? reps : `${formatarNumero(cargaNaMao(serie.carga_kg, ex))}×${reps}`
      return [{ ...comum, valor: pct, detalhe: resumirSerie(serie, ex), rotulo }]
    }
    if (metrica === 'volume') {
      return [{ ...comum, valor: t.volume_kg ?? t.series.reduce((s, x) => s + (x.carga_kg ?? 0) * x.reps, 0) }]
    }
    // Carga não anotada fica fora: zero kg seria uma queda que não houve.
    return t.melhor.carga_kg === null ? [] : [{ ...comum, valor: cargaNaMao(t.melhor.carga_kg, ex) }]
  })
}

function Recordes({ dados }: { dados: ProgressoDoExercicio }) {
  const ex = dados.exercicio
  const onde = ondeVaiACarga(ex)
  return (
    <Cartao titulo="Suas melhores marcas">
      <p className="mb-2 text-sm text-text-muted">O maior peso que você já levantou para cada número de repetições.</p>
      <table className="w-full text-left text-sm">
        <thead className="text-text-muted">
          <tr>
            <th className="pb-2 font-normal">Repetições</th>
            <th className="pb-2 font-normal">Peso{onde ? ` ${onde}` : ''}</th>
            <th className="pb-2 text-right font-normal">Quando</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-border">
          {dados.recordes.map((m) => (
            <tr key={m.reps}>
              <td className="py-2">{formatarReps(m.reps, ex)}</td>
              <td className="numero py-2 font-semibold">{m.carga_kg === null ? 'peso do corpo' : `${formatarNumero(cargaNaMao(m.carga_kg, ex))} kg`}</td>
              <td className="py-2 text-right text-text-muted">{dataRelativa(m.data)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </Cartao>
  )
}

function Historico({ dados }: { dados: ProgressoDoExercicio }) {
  const ex = dados.exercicio
  const onde = ondeVaiACarga(ex)
  const treinos = [...dados.treinos].reverse()
  return (
    <Cartao titulo="Últimos treinos">
      <ul className="flex flex-col divide-y divide-border">
        {treinos.map((t) => (
          <li key={t.sessao_id} className="flex flex-col gap-0.5 py-2.5 text-sm">
            <div className="flex items-center gap-2">
              <span className="font-semibold first-letter:uppercase">{dataRelativa(t.data)}</span>
              <span className="text-text-muted">{t.treino ?? 'Treino livre'}</span>
              {t.recorde && (
                <span className="ml-auto flex items-center gap-1 font-semibold">
                  <Trophy aria-hidden="true" className="size-4 text-xp" /> Recorde
                </span>
              )}
            </div>
            <p className="numero">{t.series.map((s) => resumirSerie(s, ex)).join(', ')}</p>
            {t.recorde && <p className="sr-only">Recorde: {resumirSerie(t.recorde, ex)}</p>}
          </li>
        ))}
      </ul>
      {ex.unidade_carga === 'kg' && (
        <p className="mt-1 text-xs text-text-muted">
          kg{onde ? ` ${onde}` : ''} × {ex.unidade_reps === 'segundos' ? 'segundos' : 'repetições'}
        </p>
      )}
    </Cartao>
  )
}
