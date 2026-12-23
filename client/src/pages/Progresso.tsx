import { ArrowUpRight, ChartLine, ChevronLeft, ChevronRight, Trophy } from 'lucide-react'
import { IndicadorAtivo } from '../components/movimento/IndicadorAtivo'
import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { Link, useParams } from 'react-router'
import { cargaNaMao, dataRelativa, descreverSerie, formatarNumero, formatarReps, ondeVaiACarga, resumirSerie } from '../academia/formato'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { progresso } from '../progresso/api'
import { GraficoProgresso, type Ponto } from '../progresso/GraficoProgresso'
import { PainelAnalise } from '../progresso/PainelAnalise'
import type { ItemDoProgresso, ProgressoDoExercicio } from '../progresso/tipos'

const TODOS = 'Todos'
const SEM_GRUPO = 'Outros'

// Quanto subiu desde o primeiro treino, no peso que se segura (de cada lado quando é por lado).
function subida(item: ItemDoProgresso): number | null {
  if (item.treinos < 2 || item.melhor.carga_kg === null || item.primeira_carga_kg === null) return null
  return cargaNaMao(item.melhor.carga_kg - item.primeira_carga_kg, item.exercicio)
}

// Quantas repetições a mais no melhor peso, comparado ao primeiro treino com ele.
function ganhoDeReps(item: ItemDoProgresso): number {
  return Math.max(0, item.melhor.reps - item.reps_na_estreia)
}

// Resumo no topo, exercícios por grupo muscular e, ao escolher um, o gráfico, as melhores
// marcas e os últimos treinos. No celular é uma coisa de cada vez; no notebook, lado a lado.
export function Progresso() {
  const { exercicio } = useParams()
  const escolhido = exercicio ? Number(exercicio) : null
  const [lista, setLista] = useState<ItemDoProgresso[] | null>(null)
  const [erro, setErro] = useState(false)
  const [grupo, setGrupo] = useState(TODOS)
  const [visao, setVisao] = useState<'exercicios' | 'analise'>('exercicios')

  useEffect(() => {
    progresso
      .lista()
      .then(setLista)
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

  const visiveis = grupo === TODOS ? lista : lista.filter((i) => (i.exercicio.grupo ?? SEM_GRUPO) === grupo)
  // No notebook, sem escolha, o detalhe mostra o primeiro da lista: a tela nunca fica vazia.
  const detalhe = escolhido ?? visiveis[0]?.exercicio.id ?? null
  const subidas = lista.map((i) => ({ item: i, kg: subida(i) })).filter((s): s is { item: ItemDoProgresso; kg: number } => s.kg !== null)
  const maior = subidas.reduce<(typeof subidas)[number] | null>((m, s) => (m === null || s.kg > m.kg ? s : m), null)
  const mostrandoAnalise = visao === 'analise' && !escolhido

  return (
    <Pagina
      acao={
        !escolhido && (
          <div role="tablist" aria-label="Visão do progresso" className="inline-flex rounded-xl border border-border bg-surface p-1">
            <button
              type="button"
              role="tab"
              aria-selected={visao === 'exercicios'}
              onClick={() => setVisao('exercicios')}
              className={`rounded-lg px-3 py-1.5 text-xs font-semibold ${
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
              className={`rounded-lg px-3 py-1.5 text-xs font-semibold ${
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
        <PainelAnalise />
      ) : (
        <>
          <div className={`mb-4 grid grid-cols-3 gap-2 md:gap-4 ${escolhido ? 'hidden lg:grid' : ''}`}>
            <Numero valor={String(lista.length)} rotulo={lista.length === 1 ? 'exercício feito' : 'exercícios feitos'} />
            <Numero valor={String(subidas.filter((s) => s.kg > 0).length)} rotulo="subiram de peso" cor="text-xp" />
            <Numero
              valor={maior && maior.kg > 0 ? `+${formatarNumero(maior.kg)} kg` : '—'}
              rotulo={maior && maior.kg > 0 ? `maior subida (${maior.item.exercicio.nome.toLowerCase()})` : 'maior subida'}
              cor="text-riqueza"
            />
          </div>

          <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,26rem)_minmax(0,1fr)]">
            <nav aria-label="Exercícios" className={`rounded-2xl border border-border bg-surface p-3 ${escolhido ? 'hidden lg:block' : ''}`}>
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
              <ul className="flex flex-col">
                {visiveis.map((item) => (
                  <li key={item.exercicio.id} className="border-t border-border first:border-t-0">
                    <ItemDaLista item={item} ativo={item.exercicio.id === detalhe} />
                  </li>
                ))}
              </ul>
            </nav>
            {detalhe !== null && (
              <div className={escolhido ? '' : 'hidden lg:block'}>
                <Detalhe key={detalhe} id={detalhe} item={lista.find((i) => i.exercicio.id === detalhe)} />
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
      <CabecalhoPagina titulo="Progresso" subtitulo="Seus melhores pesos, 1RM estimado, volume e constância" acao={acao} />
      {children}
    </>
  )
}

function Numero({ valor, rotulo, cor = '' }: { valor: string; rotulo: string; cor?: string }) {
  return (
    <div className="rounded-2xl border border-border bg-surface p-3 md:p-4">
      <span className={`numero block font-display text-2xl font-bold md:text-3xl ${cor}`}>{valor}</span>
      <span className="text-xs text-text-muted md:text-sm">{rotulo}</span>
    </div>
  )
}

function Subida({ item }: { item: ItemDoProgresso }) {
  const kg = subida(item)
  const reps = ganhoDeReps(item)
  const subiuPeso = kg !== null && kg > 0
  if (!subiuPeso && reps === 0) {
    const texto = item.treinos === 1 ? 'só 1 treino' : kg === null ? '—' : 'igual'
    return <span className="text-sm text-text-muted">{texto}</span>
  }
  return (
    <span className="flex flex-col items-end text-sm font-semibold whitespace-nowrap text-riqueza">
      {subiuPeso && (
        <span className="flex items-center gap-0.5">
          <ArrowUpRight aria-hidden="true" className="size-4" />+{formatarNumero(kg)} kg
        </span>
      )}
      {reps > 0 && <span className={subiuPeso ? 'text-xs' : ''}>+{formatarReps(reps, item.exercicio)}</span>}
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
      <Subida item={item} />
      <ChevronRight aria-hidden="true" className="size-4 shrink-0 text-text-muted lg:hidden" />
    </Link>
  )
}

type MetricaGrafico = 'carga' | '1rm' | 'volume'
type PeriodoGrafico = '30d' | '90d' | '1a' | 'tudo'

function Detalhe({ id, item }: { id: number; item?: ItemDoProgresso }) {
  const [dados, setDados] = useState<ProgressoDoExercicio | null>(null)
  const [erro, setErro] = useState(false)
  const [metrica, setMetrica] = useState<MetricaGrafico>('carga')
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
  const primeiro = dados.treinos[0]?.melhor.carga_kg
  const ultimoMelhor = dados.treinos.reduce<number | null>((m, t) => (t.melhor.carga_kg !== null && (m === null || t.melhor.carga_kg > m) ? t.melhor.carga_kg : m), null)
  const subiu = !pesoDoCorpo && primeiro != null && ultimoMelhor !== null ? cargaNaMao(ultimoMelhor - primeiro, ex) : 0

  const maisReps = item ? ganhoDeReps(item) : 0
  const cargaDoMelhor = item?.melhor.carga_kg ?? null

  const treinosFiltrados = filtrarPeriodo(dados.treinos, periodo)
  const metricaAtiva: MetricaGrafico = pesoDoCorpo ? 'carga' : metrica
  const subtituloMetrica = pesoDoCorpo
    ? 'Mais repetições por treino'
    : metricaAtiva === '1rm'
      ? '1RM estimado por treino (fórmula de Epley, carga total)'
      : metricaAtiva === 'volume'
        ? 'Volume total por treino (séries válidas × reps × carga total)'
        : `Maior peso por treino${onde ? `, ${onde}` : ''}`
  const unidadeGrafico = pesoDoCorpo
    ? 'repetições'
    : metricaAtiva === '1rm'
      ? 'kg (1RM est.)'
      : metricaAtiva === 'volume'
        ? 'kg vol.'
        : onde
          ? `kg ${onde}`
          : 'kg'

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
              {subiu > 0 && (
                <span className="flex items-center gap-1 font-semibold text-riqueza">
                  <ArrowUpRight aria-hidden="true" className="size-4" />
                  subiu {formatarNumero(subiu)} kg
                </span>
              )}
            </div>
            {maisReps > 0 && (
              <p className="mb-3 text-sm font-semibold text-riqueza">
                +{formatarReps(maisReps, ex)}
                {cargaDoMelhor !== null
                  ? ` com os mesmos ${formatarNumero(cargaNaMao(cargaDoMelhor, ex))} kg`
                  : ' desde a primeira vez'}
              </p>
            )}

            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
              {!pesoDoCorpo && (
                <div className="inline-flex rounded-xl border border-border bg-surface-2 p-0.5 text-xs">
                  {(
                    [
                      ['carga', 'Maior peso'],
                      ['1rm', '1RM estimado'],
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

            {treinosFiltrados.length < 2 ? (
              <p className="text-sm text-text-muted">O gráfico aparece a partir do segundo treino neste período.</p>
            ) : (
              <GraficoProgresso
                pontos={pontosDoGrafico({ ...dados, treinos: treinosFiltrados }, pesoDoCorpo, metricaAtiva)}
                unidade={unidadeGrafico}
                tituloReps={ex.unidade_reps === 'segundos' ? 'Segundos com esse peso' : 'Repetições com esse peso'}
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

function pontosDoGrafico(dados: ProgressoDoExercicio, pesoDoCorpo: boolean, metrica: MetricaGrafico): Ponto[] {
  const ex = dados.exercicio
  return dados.treinos.map((t) => {
    let valor = pesoDoCorpo ? t.melhor.reps : cargaNaMao(t.melhor.carga_kg ?? 0, ex)
    if (!pesoDoCorpo && metrica === '1rm') {
      valor = t.um_rm_estimado_kg ?? Math.round((t.melhor.carga_kg ?? 0) * (1 + Math.min(t.melhor.reps, 15) / 30) * 10) / 10
    } else if (!pesoDoCorpo && metrica === 'volume') {
      valor = t.volume_kg ?? t.series.reduce((s, x) => s + (x.carga_kg ?? 0) * x.reps, 0)
    }
    return {
      data: t.data,
      valor,
      detalhe: resumirSerie(t.melhor, ex),
      recorde: t.recorde !== null,
      // Só na aba de peso: nas outras as reps já entram na conta, e sem carga elas são a linha.
      reps: !pesoDoCorpo && metrica === 'carga' ? t.melhor.reps : undefined,
    }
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
