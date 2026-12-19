import { AnimatePresence, motion } from 'motion/react'
import { IndicadorAtivo } from '../components/movimento/IndicadorAtivo'
import { mola } from '../components/movimento/molas'
import { SegurarParaConfirmar } from '../components/movimento/SegurarParaConfirmar'
import { ArrowDown, ArrowUp, Check, ClipboardList, Pencil, Plus, Star, Trash2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { formatarCarga, formatarDescanso, formatarMeta, gruposDe, listarGrupos } from '../academia/formato'
import { SeletorExercicio } from '../academia/SeletorExercicio'
import type { Exercicio } from '../academia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { botao, botaoSecundario } from '../components/ui/classes'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { plano } from '../plano/api'
import { FormItemDoPlano } from '../plano/FormItemDoPlano'
import type { ItemDoPlano, Plano, RespostaPlanos, TreinoComExercicios, ValoresItem } from '../plano/tipos'

const NOVO: ValoresItem = { series: 3, reps_min: 8, reps_max: 12, carga_kg: null, descanso_s: null, sugerir_progressao: true, notas: null }

// O plano: para ler por padrão, com cada treino por extenso. Setas, edição e lixeira só
// aparecem no modo "Editar plano", para a tela do dia a dia não parecer um formulário.
// Editar o plano nunca muda o que já foi registrado.
export function Planos() {
  const [dados, setDados] = useState<RespostaPlanos | null>(null)
  const [planoId, setPlanoId] = useState<number | null>(null)
  const [treinoId, setTreinoId] = useState<number | null>(null)
  const [editandoPlano, setEditandoPlano] = useState(false)
  const [editando, setEditando] = useState<number | null>(null)
  const [novo, setNovo] = useState<Exercicio | null>(null)
  const [seletor, setSeletor] = useState(false)
  const [ocupado, setOcupado] = useState(false)
  const [erro, setErro] = useState('')

  useEffect(() => {
    plano
      .listar()
      .then(setDados)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  async function executar(acao: () => Promise<RespostaPlanos>) {
    setOcupado(true)
    setErro('')
    try {
      setDados(await acao())
      return true
    } catch (e) {
      setErro(mensagemDeErro(e))
      return false
    } finally {
      setOcupado(false)
    }
  }

  if (dados === null) {
    return (
      <>
        <CabecalhoPagina titulo="Meu plano" />
        {erro ? <p role="alert">{erro}</p> : <p className="text-text-muted">Carregando…</p>}
      </>
    )
  }
  const { planos, grupos } = dados
  if (planos.length === 0) {
    return (
      <>
        <CabecalhoPagina titulo="Meu plano" />
        <EstadoVazio Icone={ClipboardList} titulo="Nenhum plano cadastrado" texto="Importe o plano e o histórico em Ajustes." />
        <Link to="/ajustes" className={`${botaoSecundario} mx-auto mt-4 w-fit`}>
          Ir para Ajustes
        </Link>
      </>
    )
  }

  const atual = planos.find((p) => p.id === planoId) ?? planos.find((p) => p.ativo) ?? planos[0]
  const treino = atual.treinos.find((t) => t.id === treinoId) ?? atual.treinos[0]

  function sairDaEdicao() {
    setEditandoPlano(false)
    setEditando(null)
    setNovo(null)
  }

  return (
    <>
      <CabecalhoPagina
        titulo="Meu plano"
        subtitulo={atual.nome + (atual.ativo ? ' · em uso' : '')}
        acao={
          editandoPlano ? (
            <button type="button" className={`${botao} w-auto`} onClick={sairDaEdicao}>
              <Check aria-hidden="true" className="size-5" />
              Pronto
            </button>
          ) : (
            <button type="button" className={botaoSecundario} onClick={() => setEditandoPlano(true)}>
              <Pencil aria-hidden="true" className="size-4" />
              Editar plano
            </button>
          )
        }
      />

      {planos.length > 1 && (
        <div className="mb-4 flex flex-wrap items-center gap-2">
          {planos.map((p) => (
            <button
              key={p.id}
              type="button"
              aria-pressed={p.id === atual.id}
              onClick={() => setPlanoId(p.id)}
              className={`relative rounded-full border px-3 py-1.5 text-sm ${p.id === atual.id ? 'border-xp font-semibold text-bg' : 'border-border bg-surface'}`}
            >
              {p.id === atual.id && <IndicadorAtivo grupo="plano-escolhido" className="-m-px rounded-full bg-xp" />}
              <span className="relative">{p.nome}</span>
            </button>
          ))}
          {!atual.ativo && (
            <button type="button" className="text-sm font-semibold underline" disabled={ocupado} onClick={() => void executar(() => plano.ativar(atual.id))}>
              Usar este plano
            </button>
          )}
        </div>
      )}

      {erro && (
        <p role="alert" className="mb-3 rounded-xl border border-forca px-3 py-2 text-sm">
          {erro}
        </p>
      )}

      <div className="grid items-start gap-4 lg:grid-cols-[20rem_minmax(0,1fr)]">
        <div className="flex min-w-0 flex-col gap-4">
          {treino && (
            <nav aria-label="Treinos do plano" className="sem-barra -mx-4 overflow-x-auto px-4 lg:mx-0 lg:overflow-visible lg:px-0">
              <ul className="flex w-max gap-2 lg:w-auto lg:flex-col">
                {atual.treinos.map((t) => (
                  <li key={t.id}>
                    <BotaoTreino
                      treino={t}
                      ativo={t.id === treino.id}
                      aoEscolher={() => {
                        setTreinoId(t.id)
                        setEditando(null)
                        setNovo(null)
                      }}
                    />
                  </li>
                ))}
              </ul>
            </nav>
          )}
          <Prioridades
            plano={atual}
            grupos={grupos}
            ocupado={ocupado}
            aoMudar={(lista) => void executar(() => plano.prioridades(atual.id, lista))}
          />
        </div>

        {treino && (
          <section aria-label={treino.nome} className="flex min-w-0 flex-col gap-3">
            <div className="rounded-2xl border border-border bg-surface p-5">
              <h2 className="font-display text-2xl font-bold">{treino.nome}</h2>
              <p className="text-sm text-text-muted first-letter:uppercase">
                {resumoDoTreino(treino)}
              </p>
              <ol className="mt-3 flex flex-col">
                {treino.exercicios.map((it, i) => (
                  <li key={it.id} className="border-t border-border py-3">
                    {editando === it.id ? (
                      <>
                        <h3 className="mb-3 font-semibold">{it.exercicio.nome}</h3>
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
                        numero={i + 1}
                        editavel={editandoPlano}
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
              {treino.exercicios.length === 0 && <p className="text-text-muted">Nenhum exercício neste treino ainda.</p>}
            </div>

            {editandoPlano &&
              (novo ? (
                <div className="rounded-2xl border border-xp bg-surface p-4">
                  <h3 className="mb-3 font-semibold">Adicionar {novo.nome}</h3>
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
              ))}
          </section>
        )}
      </div>

      <AnimatePresence>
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
      </AnimatePresence>
    </>
  )
}

function resumoDoTreino(t: TreinoComExercicios): string {
  const n = t.exercicios.length
  const grupos = listarGrupos(gruposDe(t.exercicios.map((e) => e.exercicio)))
  return [grupos, n === 1 ? '1 exercício' : `${n} exercícios`].filter(Boolean).join(' · ')
}

function BotaoTreino({ treino, ativo, aoEscolher }: { treino: TreinoComExercicios; ativo: boolean; aoEscolher: () => void }) {
  return (
    <button
      type="button"
      aria-pressed={ativo}
      onClick={aoEscolher}
      className={`relative rounded-xl border bg-surface px-4 py-2 text-left lg:w-full lg:py-3 ${ativo ? 'border-xp' : 'border-border'}`}
    >
      {ativo && <IndicadorAtivo grupo="treino-do-plano" className="-m-px rounded-xl border border-xp bg-[color-mix(in_srgb,var(--color-xp)_12%,var(--color-surface))]" />}
      <span className="relative block font-semibold whitespace-nowrap">{treino.nome}</span>
      <span className="relative hidden text-sm text-text-muted first-letter:uppercase lg:block">{resumoDoTreino(treino)}</span>
    </button>
  )
}

// Grupos prioritários: tocar liga e desliga. A recomendação do treino do dia os favorece.
function Prioridades({
  plano: p,
  grupos,
  ocupado,
  aoMudar,
}: {
  plano: Plano
  grupos: string[]
  ocupado: boolean
  aoMudar: (grupos: string[]) => void
}) {
  if (grupos.length === 0) return null
  const ligados = new Set(p.prioridades)
  return (
    <Cartao titulo="Prioridades">
      <p className="mb-3 text-sm text-text-muted">O treino do dia dá preferência a estes grupos. Toque para ligar ou desligar.</p>
      <div className="flex flex-wrap gap-2">
        {grupos.map((g) => {
          const ligado = ligados.has(g)
          return (
            <button
              key={g}
              type="button"
              aria-pressed={ligado}
              disabled={ocupado}
              onClick={() => aoMudar(ligado ? p.prioridades.filter((x) => x !== g) : [...p.prioridades, g])}
              className={`flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-sm ${
                ligado ? 'border-xp bg-xp font-semibold text-bg' : 'border-border bg-surface-2'
              }`}
            >
              {ligado && (
                <motion.span initial={{ scale: 0, rotate: -45 }} animate={{ scale: 1, rotate: 0 }} transition={mola.elastica}>
                  <Star aria-hidden="true" className="size-3.5" />
                </motion.span>
              )}
              {g}
            </button>
          )
        })}
      </div>
    </Cartao>
  )
}

function Item({
  item,
  numero,
  editavel,
  primeiro,
  ultimo,
  ocupado,
  aoEditar,
  aoMover,
  aoRemover,
}: {
  item: ItemDoPlano
  numero: number
  editavel: boolean
  primeiro: boolean
  ultimo: boolean
  ocupado: boolean
  aoEditar: () => void
  aoMover: (d: 'cima' | 'baixo') => void
  aoRemover: () => void
}) {
  const ex = item.exercicio
  const carga = formatarCarga(item.carga_kg, ex)
  const icone = 'flex size-10 items-center justify-center rounded-xl border border-border text-text disabled:opacity-40'
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-start gap-3">
        <span className="numero w-5 pt-0.5 font-display font-semibold text-text-muted">{numero}</span>
        <div className="min-w-0 flex-1">
          <h3 className="font-semibold">{ex.nome}</h3>
          <p className="text-sm text-text-muted">
            {[formatarMeta(item, ex), carga, item.descanso_s !== null ? `descanso de ${formatarDescanso(item.descanso_s)}` : null]
              .filter(Boolean)
              .join(' · ')}
          </p>
          {item.notas && <p className="mt-1 text-sm text-text-muted">{item.notas}</p>}
          {editavel && !item.sugerir_progressao && ex.unidade_carga === 'kg' && (
            <p className="mt-1 text-xs text-text-muted">O app não avisa quando subir o peso neste exercício.</p>
          )}
        </div>
      </div>
      {editavel && (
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
          <SegurarParaConfirmar
            rotulo={`Remover ${ex.nome}`}
            aoConfirmar={aoRemover}
            disabled={ocupado}
            className={`${icone} ml-auto text-forca`}
          >
            <Trash2 aria-hidden="true" className="size-4" />
          </SegurarParaConfirmar>
        </div>
      )}
    </div>
  )
}
