import { ChartLine, ChevronLeft, ChevronRight, Trophy } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import { formatarCarga, formatarData, formatarReps, resumirSerie } from '../academia/formato'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { progresso } from '../progresso/api'
import { GraficoProgresso, type Ponto } from '../progresso/GraficoProgresso'
import type { ItemDoProgresso, ProgressoDoExercicio } from '../progresso/tipos'

// Lista dos exercícios já feitos e, ao escolher um, o gráfico, os recordes e o histórico.
// No celular é uma coisa de cada vez; no desktop, lista e detalhe lado a lado.
export function Progresso() {
  const { exercicio } = useParams()
  const escolhido = exercicio ? Number(exercicio) : null
  const [lista, setLista] = useState<ItemDoProgresso[] | null>(null)
  const [erro, setErro] = useState(false)

  useEffect(() => {
    progresso
      .lista()
      .then(setLista)
      .catch(() => setErro(true))
  }, [])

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

  return (
    <Pagina>
      <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
        <nav aria-label="Exercícios" className={escolhido ? 'hidden lg:block' : ''}>
          <ul className="flex flex-col gap-2">
            {lista.map((item) => (
              <li key={item.exercicio.id}>
                <ItemDaLista item={item} ativo={item.exercicio.id === escolhido} />
              </li>
            ))}
          </ul>
        </nav>
        {escolhido ? (
          <Detalhe key={escolhido} id={escolhido} />
        ) : (
          <p className="hidden self-start rounded-2xl border border-dashed border-border p-6 text-text-muted lg:block">
            Escolha um exercício para ver a evolução.
          </p>
        )}
      </div>
    </Pagina>
  )
}

function Pagina({ children }: { children: React.ReactNode }) {
  return (
    <>
      <CabecalhoPagina titulo="Progresso" />
      {children}
    </>
  )
}

function ItemDaLista({ item, ativo }: { item: ItemDoProgresso; ativo: boolean }) {
  const ex = item.exercicio
  return (
    <Link
      to={`/progresso/${ex.id}`}
      aria-current={ativo ? 'page' : undefined}
      className={`flex items-center gap-3 rounded-2xl border px-4 py-3 ${
        ativo ? 'border-text bg-surface-2' : 'border-border bg-surface'
      }`}
    >
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate font-semibold">{ex.nome}</span>
        <span className="text-sm text-text-muted">
          <span className="numero">{item.treinos}</span> {item.treinos === 1 ? 'treino' : 'treinos'} · última vez{' '}
          <span className="numero">{formatarData(item.ultima_vez)}</span>
        </span>
      </span>
      <span className="numero shrink-0 text-sm font-semibold">{resumirSerie(item.melhor, ex)}</span>
      <ChevronRight aria-hidden="true" className="size-4 shrink-0 text-text-muted" />
    </Link>
  )
}

function Detalhe({ id }: { id: number }) {
  const [dados, setDados] = useState<ProgressoDoExercicio | null>(null)
  const [erro, setErro] = useState(false)

  useEffect(() => {
    progresso
      .exercicio(id)
      .then(setDados)
      .catch(() => setErro(true))
  }, [id])

  const voltar = (
    <Link to="/progresso" className="flex items-center gap-1 text-sm text-text-muted lg:hidden">
      <ChevronLeft aria-hidden="true" className="size-4" /> Exercícios
    </Link>
  )
  if (erro) return <div className="flex flex-col gap-3">{voltar}<p role="alert">Exercício não encontrado.</p></div>
  if (!dados) return <div className="flex flex-col gap-3">{voltar}<p className="text-text-muted">Carregando…</p></div>

  const ex = dados.exercicio
  const pesoDoCorpo = ex.unidade_carga === 'peso_corporal' || dados.treinos.every((t) => t.melhor.carga_kg === null)

  return (
    <section aria-labelledby="titulo-exercicio" className="flex min-w-0 flex-col gap-4 lg:sticky lg:top-6 lg:self-start">
      {voltar}
      <h2 id="titulo-exercicio" className="font-display text-2xl font-bold">
        {ex.nome}
      </h2>
      {dados.treinos.length === 0 ? (
        <p className="text-text-muted">Este exercício ainda não tem treino concluído.</p>
      ) : (
        <>
          <Cartao titulo={pesoDoCorpo ? 'Mais reps por treino' : ex.por_lado ? 'Maior carga por treino (por lado)' : 'Maior carga por treino'}>
            {dados.treinos.length < 2 ? (
              <p className="text-sm text-text-muted">O gráfico aparece a partir do segundo treino.</p>
            ) : (
              <GraficoProgresso pontos={pontosDoGrafico(dados, pesoDoCorpo)} unidade={pesoDoCorpo ? 'reps' : ex.por_lado ? 'kg por lado' : 'kg'} />
            )}
          </Cartao>
          <Recordes dados={dados} />
          <Historico dados={dados} />
        </>
      )}
    </section>
  )
}

function pontosDoGrafico(dados: ProgressoDoExercicio, pesoDoCorpo: boolean): Ponto[] {
  const ex = dados.exercicio
  return dados.treinos.map((t) => ({
    data: t.data,
    valor: pesoDoCorpo ? t.melhor.reps : ex.por_lado ? (t.melhor.carga_kg ?? 0) / 2 : (t.melhor.carga_kg ?? 0),
    detalhe: resumirSerie(t.melhor, ex),
    recorde: t.recorde !== null,
  }))
}

function Recordes({ dados }: { dados: ProgressoDoExercicio }) {
  const ex = dados.exercicio
  return (
    <Cartao titulo="Recordes">
      <p className="mb-3 text-sm text-text-muted">A maior carga para cada número de reps, quando nenhuma outra marca supera.</p>
      <table className="w-full text-left">
        <thead className="text-sm text-text-muted">
          <tr>
            <th className="pb-2 font-normal">Reps</th>
            <th className="pb-2 font-normal">Carga</th>
            <th className="pb-2 text-right font-normal">Desde</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-border">
          {dados.recordes.map((m) => (
            <tr key={m.reps}>
              <td className="numero py-2">{formatarReps(m.reps, ex)}</td>
              <td className="numero py-2 font-semibold">{formatarCarga(m.carga_kg, ex) ?? '—'}</td>
              <td className="numero py-2 text-right text-text-muted">{formatarData(m.data)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </Cartao>
  )
}

function Historico({ dados }: { dados: ProgressoDoExercicio }) {
  const ex = dados.exercicio
  const treinos = [...dados.treinos].reverse()
  return (
    <Cartao titulo="Histórico">
      <ul className="flex flex-col divide-y divide-border">
        {treinos.map((t) => (
          <li key={t.sessao_id} className="flex flex-col gap-1 py-3">
            <div className="flex items-center gap-2">
              <span className="numero font-semibold">{formatarData(t.data)}</span>
              <span className="text-sm text-text-muted">{t.treino ?? 'Treino livre'}</span>
              {t.importado && (
                <span className="rounded-full border border-border px-2 text-xs text-text-muted">importado</span>
              )}
              {t.recorde && (
                <span className="ml-auto flex items-center gap-1 text-sm font-semibold">
                  <Trophy aria-hidden="true" className="size-4 text-xp" /> Recorde
                </span>
              )}
            </div>
            <p className="numero text-sm">{t.series.map((s) => resumirSerie(s, ex)).join(' · ')}</p>
            {t.recorde && <p className="sr-only">Recorde: {resumirSerie(t.recorde, ex)}</p>}
          </li>
        ))}
      </ul>
    </Cartao>
  )
}
