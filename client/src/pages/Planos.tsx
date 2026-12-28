import { AnimatePresence, motion } from 'motion/react'
import { IndicadorAtivo } from '../components/movimento/IndicadorAtivo'
import { mola } from '../components/movimento/molas'
import { SegurarParaConfirmar } from '../components/movimento/SegurarParaConfirmar'
import { ArrowDown, ArrowUp, BookOpen, Check, ClipboardList, GripVertical, Pencil, Plus, Star, Trash2 } from 'lucide-react'
import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { formatarCarga, formatarDescanso, formatarMeta, gruposDe, listarGrupos } from '../academia/formato'
import { ReferenciaExercicio } from '../academia/ReferenciaExercicio'
import { AvisoDeExcesso } from '../academia/TreinoDoDia'
import { SeletorExercicio } from '../academia/SeletorExercicio'
import type { Exercicio } from '../academia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { botao, botaoSecundario, campo } from '../components/ui/classes'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { Guia } from '../components/ui/Guia'
import { plano } from '../plano/api'
import { FormItemDoPlano } from '../plano/FormItemDoPlano'
import type { ItemDoPlano, Plano, RespostaPlanos, TreinoComExercicios, ValoresItem } from '../plano/tipos'

// O que mudar no exercício que parou de evoluir, pelo motivo (a causa que vem da análise).
const PASSOS_DO_AJUSTE: Record<string, string[] | undefined> = {
  no_limite: ['Em Séries, tire 1.', 'Em Descanso, some 30 segundos.', 'Toque em Salvar. Daqui a uma semana, volte ao que era.'],
  esforco_bom: ['Mude as repetições: se faz 8 a 10, tente 10 a 12.', 'Ou, em Descanso, some 30 segundos.', 'Toque em Salvar.'],
}

const NOVO: ValoresItem = { series: 3, reps_min: 8, reps_max: 12, carga_kg: null, descanso_s: null, sugerir_progressao: true, notas: null }

// O plano: para ler por padrão, com cada treino por extenso. Setas, arrastar, edição e lixeira só
// aparecem no modo "Editar plano", para a tela do dia a dia não parecer um formulário.
// Editar o plano nunca muda o que já foi registrado.
export function Planos() {
  const [dados, setDados] = useState<RespostaPlanos | null>(null)
  const [planoId, setPlanoId] = useState<number | null>(null)
  const [treinoId, setTreinoId] = useState<number | null>(null)
  const [editandoPlano, setEditandoPlano] = useState(false)
  const [criandoPlano, setCriandoPlano] = useState(false)
  const [editando, setEditando] = useState<number | null>(null)
  const [referenciaId, setReferenciaId] = useState<number | null>(null)
  const [novo, setNovo] = useState<Exercicio | null>(null)
  const [seletor, setSeletor] = useState(false)
  const [arrastandoId, setArrastandoId] = useState<number | null>(null)
  const [nomeNovoTreino, setNomeNovoTreino] = useState('')
  const [renomearPlanoTxt, setRenomearPlanoTxt] = useState('')
  const [renomearTreinoTxt, setRenomearTreinoTxt] = useState('')
  const [ocupado, setOcupado] = useState(false)
  const [erro, setErro] = useState('')
  // ?exercicio=&ajuste= vem de um aviso do Progresso: abre já editando o exercício, com o que mudar.
  const [parametros] = useSearchParams()
  const pedido = Number(parametros.get('exercicio'))
  const passos = PASSOS_DO_AJUSTE[parametros.get('ajuste') ?? '']
  const [guiado, setGuiado] = useState<number | null>(null)
  const guiaRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    plano
      .listar()
      .then((r) => {
        setDados(r)
        const treinoDoPedido = r.planos.find((p) => p.ativo)?.treinos.find((t) => t.exercicios.some((i) => i.exercicio.id === pedido))
        const item = treinoDoPedido?.exercicios.find((i) => i.exercicio.id === pedido)
        if (!passos || !treinoDoPedido || !item) return
        setTreinoId(treinoDoPedido.id)
        setEditandoPlano(true)
        setEditando(item.id)
        setGuiado(item.id)
      })
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [pedido, passos])

  useEffect(() => {
    if (guiado !== null) guiaRef.current?.scrollIntoView?.({ block: 'center' })
  }, [guiado])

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
        {criandoPlano ? (
          <FormNovoPlano
            ocupado={ocupado}
            aoCancelar={() => setCriandoPlano(false)}
            aoCriar={(nome, treinos) =>
              void executar(() => plano.criar(nome, treinos)).then((ok) => ok && setCriandoPlano(false))
            }
          />
        ) : (
          <>
            <EstadoVazio
              Icone={ClipboardList}
              titulo="Nenhum plano cadastrado"
              texto="Crie seu primeiro plano do zero ou importe o plano e o histórico em Ajustes."
            />
            <div className="mt-4 flex flex-wrap justify-center gap-2">
              <button type="button" className={`${botao} w-auto`} onClick={() => setCriandoPlano(true)}>
                <Plus aria-hidden="true" className="size-4" /> Criar plano
              </button>
              <Link to="/ajustes" className={`${botaoSecundario} w-fit`}>
                Ir para Ajustes
              </Link>
            </div>
          </>
        )}
      </>
    )
  }

  const atual = planos.find((p) => p.id === planoId) ?? planos.find((p) => p.ativo) ?? planos[0]
  const treino = atual.treinos.find((t) => t.id === treinoId) ?? atual.treinos[0]

  function sairDaEdicao() {
    setEditandoPlano(false)
    setEditando(null)
    setNovo(null)
    setRenomearPlanoTxt('')
    setRenomearTreinoTxt('')
    setNomeNovoTreino('')
  }

  function aoSoltarExercicio(destinoId: number) {
    if (!treino || arrastandoId === null || arrastandoId === destinoId) {
      setArrastandoId(null)
      return
    }
    const ids = treino.exercicios.map((e) => e.id)
    const origemIdx = ids.indexOf(arrastandoId)
    const destinoIdx = ids.indexOf(destinoId)
    setArrastandoId(null)
    if (origemIdx < 0 || destinoIdx < 0) return
    const novaOrdem = [...ids]
    const [movido] = novaOrdem.splice(origemIdx, 1)
    novaOrdem.splice(destinoIdx, 0, movido)
    void executar(() => plano.reordenar(treino.id, novaOrdem))
  }

  return (
    <>
      <CabecalhoPagina
        titulo="Meu plano"
        subtitulo={atual.nome + (atual.ativo ? ' · em uso' : '')}
        acao={
          <div className="flex items-center gap-2">
            {!editandoPlano && (
              <button type="button" className={botaoSecundario} onClick={() => setCriandoPlano((v) => !v)}>
                <Plus aria-hidden="true" className="size-4" />
                Novo plano
              </button>
            )}
            {editandoPlano ? (
              <button type="button" className={`${botao} w-auto`} onClick={sairDaEdicao}>
                <Check aria-hidden="true" className="size-5" />
                Pronto
              </button>
            ) : (
              <button type="button" className={botaoSecundario} onClick={() => setEditandoPlano(true)}>
                <Pencil aria-hidden="true" className="size-4" />
                Editar plano
              </button>
            )}
          </div>
        }
      />

      {criandoPlano && (
        <div className="mb-4">
          <FormNovoPlano
            ocupado={ocupado}
            aoCancelar={() => setCriandoPlano(false)}
            aoCriar={(nome, treinos) =>
              void executar(() => plano.criar(nome, treinos)).then((ok) => ok && setCriandoPlano(false))
            }
          />
        </div>
      )}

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

      {editandoPlano && (
        <Cartao className="mb-4 space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className={`${campo} max-w-xs`}
              placeholder={atual.nome}
              aria-label="Novo nome do plano"
              value={renomearPlanoTxt}
              onChange={(e) => setRenomearPlanoTxt(e.target.value)}
            />
            <button
              type="button"
              disabled={ocupado || !renomearPlanoTxt.trim()}
              onClick={() =>
                void executar(() => plano.renomear(atual.id, renomearPlanoTxt.trim())).then((ok) => ok && setRenomearPlanoTxt(''))
              }
              className={botaoSecundario}
            >
              Renomear plano
            </button>
            <SegurarParaConfirmar
              rotulo={`Apagar plano ${atual.nome}`}
              disabled={ocupado}
              aoConfirmar={() => void executar(() => plano.apagar(atual.id)).then((ok) => ok && setPlanoId(null))}
              className="ml-auto rounded-xl border border-forca/40 px-3 py-2 text-xs font-semibold text-forca"
            >
              <Trash2 aria-hidden="true" className="size-4" />
              Segure para apagar plano
            </SegurarParaConfirmar>
          </div>
        </Cartao>
      )}

      {erro && (
        <p role="alert" className="mb-3 rounded-xl border border-forca px-3 py-2 text-sm">
          {erro}
        </p>
      )}

      <div className="grid items-start gap-4 lg:grid-cols-[20rem_minmax(0,1fr)]">
        <div className="flex min-w-0 flex-col gap-4 lg:sticky lg:top-6">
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
                        setReferenciaId(null)
                      }}
                    />
                  </li>
                ))}
              </ul>
            </nav>
          )}

          {editandoPlano && (
            <form
              onSubmit={(e) => {
                e.preventDefault()
                if (!nomeNovoTreino.trim()) return
                void executar(() => plano.adicionarTreino(atual.id, nomeNovoTreino.trim())).then((ok) => ok && setNomeNovoTreino(''))
              }}
              className="flex gap-2"
            >
              <input
                className={campo}
                placeholder="Novo treino (ex.: Full Body)"
                aria-label="Nome do novo treino"
                value={nomeNovoTreino}
                onChange={(e) => setNomeNovoTreino(e.target.value)}
              />
              <button type="submit" disabled={ocupado || !nomeNovoTreino.trim()} className={botaoSecundario}>
                <Plus aria-hidden="true" className="size-4" />
              </button>
            </form>
          )}

          <DistribuicaoDoPlano plano={atual} />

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
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div>
                  <h2 className="font-display text-2xl font-bold">{treino.nome}</h2>
                  <p className="text-sm text-text-muted first-letter:uppercase">{resumoDoTreino(treino)}</p>
                </div>
                {editandoPlano && (
                  <div className="flex flex-wrap items-center gap-2">
                    <input
                      className={`${campo} w-40 py-1.5 text-xs`}
                      placeholder="Renomear treino"
                      aria-label="Novo nome do treino"
                      value={renomearTreinoTxt}
                      onChange={(e) => setRenomearTreinoTxt(e.target.value)}
                    />
                    <button
                      type="button"
                      disabled={ocupado || !renomearTreinoTxt.trim()}
                      onClick={() =>
                        void executar(() => plano.renomearTreino(treino.id, renomearTreinoTxt.trim())).then(
                          (ok) => ok && setRenomearTreinoTxt(''),
                        )
                      }
                      className="rounded-xl border border-border bg-surface-2 px-3 py-1.5 text-xs font-semibold"
                    >
                      Renomear
                    </button>
                    <SegurarParaConfirmar
                      rotulo={`Apagar treino ${treino.nome}`}
                      disabled={ocupado}
                      aoConfirmar={() => void executar(() => plano.apagarTreino(treino.id)).then((ok) => ok && setTreinoId(null))}
                      className="rounded-xl border border-forca/40 px-2.5 py-1.5 text-xs font-semibold text-forca"
                    >
                      <Trash2 aria-hidden="true" className="size-3.5" />
                    </SegurarParaConfirmar>
                  </div>
                )}
              </div>

              {editandoPlano && treino.exercicios.length > 1 && (
                <p className="mt-2 hidden text-xs text-text-muted lg:block">
                  Dica: no computador você também pode arrastar os exercícios pela alça para reordenar.
                </p>
              )}

              {(treino.excessos ?? []).map((e) => (
                <AvisoDeExcesso key={e.musculo} excesso={e} />
              ))}

              <ol className="mt-3 flex flex-col">
                {treino.exercicios.map((it, i) => (
                  <li
                    key={it.id}
                    draggable={editandoPlano && editando !== it.id}
                    onDragStart={() => setArrastandoId(it.id)}
                    onDragOver={(e) => {
                      if (editandoPlano) e.preventDefault()
                    }}
                    onDrop={() => aoSoltarExercicio(it.id)}
                    className={`border-t border-border py-3 ${arrastandoId === it.id ? 'opacity-50' : ''}`}
                  >
                    {editando === it.id ? (
                      <>
                        <h3 className="mb-3 font-semibold">{it.exercicio.nome}</h3>
                        {guiado === it.id && passos && (
                          <div ref={guiaRef} className="mb-3">
                            <Guia titulo="O que mudar" passos={passos} />
                          </div>
                        )}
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
                      <div className="space-y-3">
                        <Item
                          item={it}
                          numero={i + 1}
                          editavel={editandoPlano}
                          primeiro={i === 0}
                          ultimo={i === treino.exercicios.length - 1}
                          ocupado={ocupado}
                          referenciaAberta={referenciaId === it.id}
                          aoAlternarReferencia={() => setReferenciaId((atualRef) => (atualRef === it.id ? null : it.id))}
                          aoEditar={() => setEditando(it.id)}
                          aoMover={(d) => void executar(() => plano.mover(it.id, d))}
                          aoRemover={() => void executar(() => plano.remover(it.id))}
                        />
                        {referenciaId === it.id && (
                          <ReferenciaExercicio
                            exercicio={it.exercicio}
                            aoAtualizar={() => void executar(() => plano.listar())}
                            aoFechar={() => setReferenciaId(null)}
                          />
                        )}
                      </div>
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

function FormNovoPlano({
  ocupado,
  aoCriar,
  aoCancelar,
}: {
  ocupado: boolean
  aoCriar: (nome: string, treinos: string[]) => void
  aoCancelar: () => void
}) {
  const [nome, setNome] = useState('')
  const [treinosTxt, setTreinosTxt] = useState('Push A, Pull A, Legs A')

  function enviar(e: FormEvent) {
    e.preventDefault()
    if (!nome.trim()) return
    const treinos = treinosTxt
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean)
    aoCriar(nome.trim(), treinos.length > 0 ? treinos : ['Treino A'])
  }

  return (
    <Cartao titulo="Criar novo plano">
      <form onSubmit={enviar} className="space-y-3">
        <label className="block space-y-1 text-xs">
          <span className="font-medium text-text-muted">Nome do plano</span>
          <input className={campo} value={nome} onChange={(e) => setNome(e.target.value)} placeholder="Ex.: Hipertrofia PPL 6x" required />
        </label>
        <label className="block space-y-1 text-xs">
          <span className="font-medium text-text-muted">Treinos iniciais (separados por vírgula)</span>
          <input className={campo} value={treinosTxt} onChange={(e) => setTreinosTxt(e.target.value)} placeholder="Push A, Pull A, Legs A" />
        </label>
        <div className="flex gap-2">
          <button type="submit" disabled={ocupado || !nome.trim()} className={`${botao} w-auto`}>
            Criar plano
          </button>
          <button type="button" onClick={aoCancelar} className={botaoSecundario}>
            Cancelar
          </button>
        </div>
      </form>
    </Cartao>
  )
}

function DistribuicaoDoPlano({ plano: p }: { plano: Plano }) {
  const porGrupo = new Map<string, number>()
  for (const t of p.treinos) {
    for (const it of t.exercicios) {
      const g = it.exercicio.grupo || 'Outros'
      porGrupo.set(g, (porGrupo.get(g) ?? 0) + it.series)
    }
  }
  const lista = [...porGrupo.entries()].sort((a, b) => b[1] - a[1])
  if (lista.length === 0) return null
  return (
    <Cartao titulo="Séries por ciclo do plano">
      <div className="flex flex-wrap gap-1.5">
        {lista.map(([g, s]) => (
          <span key={g} className="rounded-lg border border-border bg-surface-2 px-2.5 py-1 text-xs">
            <strong className="text-text">{g}</strong> <span className="numero text-text-muted">{s} séries</span>
          </span>
        ))}
      </div>
    </Cartao>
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
  referenciaAberta,
  aoAlternarReferencia,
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
  referenciaAberta: boolean
  aoAlternarReferencia: () => void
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
        {editavel && (
          <span aria-hidden="true" className="hidden pt-1 text-text-muted cursor-grab lg:inline">
            <GripVertical className="size-4" />
          </span>
        )}
        <span className="numero w-5 pt-0.5 font-display font-semibold text-text-muted">{numero}</span>
        <div className="min-w-0 flex-1">
          <div className="flex items-start justify-between gap-2">
            <h3 className="font-semibold">{ex.nome}</h3>
            <button
              type="button"
              onClick={aoAlternarReferencia}
              className="inline-flex shrink-0 items-center gap-1 rounded-lg border border-border bg-surface-2 px-2 py-1 text-xs font-medium text-text-muted hover:text-text"
            >
              <BookOpen aria-hidden="true" className="size-3.5 text-xp" />
              {referenciaAberta ? 'Fechar guia' : 'Guia'}
            </button>
          </div>
          <p className="text-sm text-text-muted">
            {[formatarMeta(item, ex), carga, item.descanso_s !== null ? `descanso de ${formatarDescanso(item.descanso_s)}` : null]
              .filter(Boolean)
              .join(' · ')}
          </p>
          {ex.notas_setup && <p className="mt-0.5 text-xs text-xp">Regulagem: {ex.notas_setup}</p>}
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
