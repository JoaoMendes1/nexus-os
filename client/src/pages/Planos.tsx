import { ArrowDown, ArrowUp, ClipboardList, Pencil, Plus, Trash2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { formatarCarga, formatarTempo } from '../academia/formato'
import { SeletorExercicio } from '../academia/SeletorExercicio'
import type { Exercicio } from '../academia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { botaoSecundario } from '../components/ui/classes'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { plano } from '../plano/api'
import { FormItemDoPlano } from '../plano/FormItemDoPlano'
import type { ItemDoPlano, Plano, ValoresItem } from '../plano/tipos'

const NOVO: ValoresItem = { series: 3, reps_min: 8, reps_max: 12, carga_kg: null, descanso_s: null, sugerir_progressao: true, notas: null }

// O plano: treinos em abas, exercícios de cada treino com o alvo. Editar o plano nunca muda o
// que já foi registrado.
export function Planos() {
  const [planos, setPlanos] = useState<Plano[] | null>(null)
  const [planoId, setPlanoId] = useState<number | null>(null)
  const [treinoId, setTreinoId] = useState<number | null>(null)
  const [editando, setEditando] = useState<number | null>(null)
  const [novo, setNovo] = useState<Exercicio | null>(null)
  const [seletor, setSeletor] = useState(false)
  const [ocupado, setOcupado] = useState(false)
  const [erro, setErro] = useState('')

  useEffect(() => {
    plano
      .listar()
      .then(setPlanos)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  async function executar(acao: () => Promise<Plano[]>) {
    setOcupado(true)
    setErro('')
    try {
      setPlanos(await acao())
      return true
    } catch (e) {
      setErro(mensagemDeErro(e))
      return false
    } finally {
      setOcupado(false)
    }
  }

  if (planos === null) {
    return (
      <>
        <CabecalhoPagina titulo="Planos" />
        {erro ? <p role="alert">{erro}</p> : <p className="text-text-muted">Carregando…</p>}
      </>
    )
  }
  if (planos.length === 0) {
    return (
      <>
        <CabecalhoPagina titulo="Planos" />
        <EstadoVazio Icone={ClipboardList} titulo="Nenhum plano cadastrado" texto="Importe o plano e o histórico em Ajustes." />
        <Link to="/ajustes" className={`${botaoSecundario} mx-auto mt-4 w-fit`}>
          Ir para Ajustes
        </Link>
      </>
    )
  }

  const atual = planos.find((p) => p.id === planoId) ?? planos.find((p) => p.ativo) ?? planos[0]
  const treino = atual.treinos.find((t) => t.id === treinoId) ?? atual.treinos[0]

  return (
    <>
      <CabecalhoPagina titulo="Planos" subtitulo={atual.nome + (atual.ativo ? ' · ativo' : '')} />

      {planos.length > 1 && (
        <div className="mb-4 flex flex-wrap items-center gap-2">
          {planos.map((p) => (
            <button
              key={p.id}
              type="button"
              aria-pressed={p.id === atual.id}
              onClick={() => setPlanoId(p.id)}
              className={`rounded-full border px-3 py-1.5 text-sm ${p.id === atual.id ? 'border-text bg-surface-2 font-semibold' : 'border-border'}`}
            >
              {p.nome}
            </button>
          ))}
          {!atual.ativo && (
            <button type="button" className="text-sm font-semibold underline" disabled={ocupado} onClick={() => void executar(() => plano.ativar(atual.id))}>
              Usar este plano
            </button>
          )}
        </div>
      )}

      {treino && (
        <nav aria-label="Treinos do plano" className="-mx-4 mb-4 overflow-x-auto px-4">
          <div className="flex w-max gap-2">
            {atual.treinos.map((t) => (
              <button
                key={t.id}
                type="button"
                aria-pressed={t.id === treino.id}
                onClick={() => {
                  setTreinoId(t.id)
                  setEditando(null)
                }}
                className={`rounded-xl border px-4 py-2 font-semibold ${t.id === treino.id ? 'border-text bg-text text-bg' : 'border-border bg-surface'}`}
              >
                {t.nome}
              </button>
            ))}
          </div>
        </nav>
      )}

      {erro && (
        <p role="alert" className="mb-3 rounded-xl border border-border bg-surface-2 px-3 py-2 text-sm">
          {erro}
        </p>
      )}

      {treino && (
        <section aria-label={treino.nome} className="flex flex-col gap-3 lg:max-w-3xl">
          <ol className="flex flex-col gap-3">
            {treino.exercicios.map((it, i) => (
              <li key={it.id} className="rounded-2xl border border-border bg-surface p-4">
                {editando === it.id ? (
                  <>
                    <h2 className="mb-3 font-semibold">{it.exercicio.nome}</h2>
                    <FormItemDoPlano
                      exercicio={it.exercicio}
                      inicial={it}
                      ocupado={ocupado}
                      rotuloEnviar="Salvar"
                      aoCancelar={() => setEditando(null)}
                      aoEnviar={(v) => void executar(() => plano.editar(it.id, v)).then((ok) => ok && setEditando(null))}
                    />
                  </>
                ) : (
                  <Item
                    item={it}
                    primeiro={i === 0}
                    ultimo={i === treino.exercicios.length - 1}
                    ocupado={ocupado}
                    aoEditar={() => setEditando(it.id)}
                    aoMover={(d) => void executar(() => plano.mover(it.id, d))}
                    aoRemover={() => void executar(() => plano.remover(it.id))}
                  />
                )}
              </li>
            ))}
          </ol>

          {novo ? (
            <div className="rounded-2xl border border-text bg-surface p-4">
              <h2 className="mb-3 font-semibold">Adicionar {novo.nome}</h2>
              <FormItemDoPlano
                exercicio={novo}
                inicial={NOVO}
                ocupado={ocupado}
                rotuloEnviar="Adicionar"
                aoCancelar={() => setNovo(null)}
                aoEnviar={(v) => void executar(() => plano.adicionar(treino.id, novo.id, v)).then((ok) => ok && setNovo(null))}
              />
            </div>
          ) : (
            <button type="button" className={botaoSecundario} onClick={() => setSeletor(true)}>
              <Plus aria-hidden="true" className="size-4" /> Adicionar exercício a {treino.nome}
            </button>
          )}
        </section>
      )}

      {seletor && treino && (
        <SeletorExercicio
          titulo={`Adicionar a ${treino.nome}`}
          aoFechar={() => setSeletor(false)}
          aoEscolher={(ex) => {
            setSeletor(false)
            setNovo(ex)
          }}
        />
      )}
    </>
  )
}

function Item({
  item,
  primeiro,
  ultimo,
  ocupado,
  aoEditar,
  aoMover,
  aoRemover,
}: {
  item: ItemDoPlano
  primeiro: boolean
  ultimo: boolean
  ocupado: boolean
  aoEditar: () => void
  aoMover: (d: 'cima' | 'baixo') => void
  aoRemover: () => void
}) {
  const [confirmando, setConfirmando] = useState(false)
  const ex = item.exercicio
  const faixa = item.reps_min === item.reps_max ? `${item.reps_min}` : `${item.reps_min}–${item.reps_max}`
  const icone = 'flex size-10 items-center justify-center rounded-xl border border-border text-text disabled:opacity-40'
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-start gap-3">
        <span className="numero w-5 pt-0.5 text-text-muted">{item.posicao}</span>
        <div className="min-w-0 flex-1">
          <h2 className="font-semibold">{ex.nome}</h2>
          <p className="text-sm text-text-muted">
            <span className="numero text-text">
              {item.series} × {faixa}
            </span>
            {item.carga_kg !== null && <> · {formatarCarga(item.carga_kg, ex)}</>}
            {item.descanso_s !== null && <> · descanso <span className="numero">{formatarTempo(item.descanso_s)}</span></>}
          </p>
          {item.notas && <p className="mt-1 text-sm text-text-muted">{item.notas}</p>}
          {!item.sugerir_progressao && ex.unidade_carga === 'kg' && (
            <p className="mt-1 text-xs text-text-muted">Sem sugestão de aumento de carga</p>
          )}
        </div>
      </div>
      <div className="flex items-center gap-2 pl-8">
        <button type="button" className={icone} disabled={ocupado || primeiro} onClick={() => aoMover('cima')} aria-label={`Subir ${ex.nome}`}>
          <ArrowUp aria-hidden="true" className="size-4" />
        </button>
        <button type="button" className={icone} disabled={ocupado || ultimo} onClick={() => aoMover('baixo')} aria-label={`Descer ${ex.nome}`}>
          <ArrowDown aria-hidden="true" className="size-4" />
        </button>
        <button type="button" className={`${icone} w-auto gap-1.5 px-3 text-sm`} onClick={aoEditar}>
          <Pencil aria-hidden="true" className="size-4" /> Editar
        </button>
        {confirmando ? (
          <span className="ml-auto flex gap-2">
            <button type="button" className={`${icone} w-auto px-3 text-sm`} onClick={() => setConfirmando(false)}>
              Manter
            </button>
            <button type="button" className={`${icone} w-auto border-text bg-text px-3 text-sm font-semibold text-bg`} disabled={ocupado} onClick={aoRemover}>
              Remover do plano
            </button>
          </span>
        ) : (
          <button type="button" className={`${icone} ml-auto`} onClick={() => setConfirmando(true)} aria-label={`Remover ${ex.nome}`}>
            <Trash2 aria-hidden="true" className="size-4" />
          </button>
        )}
      </div>
    </div>
  )
}
