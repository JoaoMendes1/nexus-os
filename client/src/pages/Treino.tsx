import { ChevronLeft, ChevronRight, Dumbbell, Flag, Play, Plus } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { academia } from '../academia/api'
import { useDescanso, DESCANSO_PADRAO_S } from '../academia/descanso'
import { ExercicioAtual, UltimaVez } from '../academia/ExercicioAtual'
import { formatarHora, formatarNumero } from '../academia/formato'
import { SeletorExercicio } from '../academia/SeletorExercicio'
import { TimerDescanso } from '../academia/TimerDescanso'
import type { Estado, ExercicioDaSessao, SessaoAtual } from '../academia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { botao, botaoSecundario, campo } from '../components/ui/classes'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { nomeDoMotivo } from '../xp/tipos'

export function Treino() {
  const [estado, setEstado] = useState<Estado | null>(null)
  const [erro, setErro] = useState('')
  const [ocupado, setOcupado] = useState(false)

  useEffect(() => {
    academia
      .estado()
      .then(setEstado)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  // Toda ação devolve o estado inteiro. Devolve true se deu certo, para o formulário saber
  // se limpa ou mantém o que foi digitado.
  const executar = useCallback(async (acao: () => Promise<Estado>) => {
    setOcupado(true)
    setErro('')
    try {
      setEstado(await acao())
      return true
    } catch (e) {
      setErro(mensagemDeErro(e))
      return false
    } finally {
      setOcupado(false)
    }
  }, [])

  return (
    <>
      {estado === null && (
        <>
          <CabecalhoPagina titulo="Treino" />
          {!erro && <p className="text-text-muted">Carregando…</p>}
        </>
      )}
      {estado && !estado.sessao && <SemTreino estado={estado} ocupado={ocupado} executar={executar} />}
      {estado?.sessao && <TreinoAoVivo sessao={estado.sessao} ocupado={ocupado} executar={executar} />}
      {erro && (
        <p role="alert" className="mt-4 rounded-xl border border-forca px-4 py-3 text-sm">
          {erro}
        </p>
      )}
    </>
  )
}

type Executar = (acao: () => Promise<Estado>) => Promise<boolean>

function SemTreino({ estado, ocupado, executar }: { estado: Estado; ocupado: boolean; executar: Executar }) {
  const { proximo, treinos } = estado
  const outros = treinos.filter((t) => t.id !== proximo?.id)
  return (
    <>
      <CabecalhoPagina titulo="Treino" subtitulo={proximo ? `Plano: ${proximo.plano}` : undefined} />
      <div className="flex max-w-md flex-col gap-4">
        {estado.concluido && <ResumoConcluido concluido={estado.concluido} />}
        {proximo ? (
          <Cartao titulo="Próximo da sequência">
            <p className="mb-4 font-display text-3xl font-bold">{proximo.nome}</p>
            <button type="button" className={botao} disabled={ocupado} onClick={() => void executar(() => academia.comecar(proximo.id))}>
              <Play aria-hidden="true" className="size-5" />
              Começar {proximo.nome}
            </button>
          </Cartao>
        ) : (
          <EstadoVazio
            Icone={Dumbbell}
            titulo="Nenhum plano de treino ainda"
            texto="Comece um treino livre e escolha os exercícios na hora. O plano entra com a importação do PPL."
          />
        )}
        {outros.length > 0 && (
          <Cartao titulo="Outro treino do plano">
            <div className="flex flex-wrap gap-2">
              {outros.map((t) => (
                <button
                  key={t.id}
                  type="button"
                  className={botaoSecundario}
                  disabled={ocupado}
                  onClick={() => void executar(() => academia.comecar(t.id))}
                >
                  {t.nome}
                </button>
              ))}
            </div>
          </Cartao>
        )}
        <button type="button" className={botaoSecundario} disabled={ocupado} onClick={() => void executar(() => academia.comecar(null))}>
          <Plus aria-hidden="true" className="size-5" />
          Treino livre
        </button>
      </div>
    </>
  )
}

// Abre no primeiro exercício que ainda não bateu as séries do plano.
function exercicioInicial(s: SessaoAtual): number | null {
  const pendente = s.exercicios.find((e) => e.series.length < (e.alvo?.series ?? 1))
  return (pendente ?? s.exercicios[0])?.id ?? null
}

function TreinoAoVivo({ sessao, ocupado, executar }: { sessao: SessaoAtual; ocupado: boolean; executar: Executar }) {
  const [focoId, setFocoId] = useState<number | null>(() => exercicioInicial(sessao))
  const [seletor, setSeletor] = useState<null | 'adicionar' | { trocar: ExercicioDaSessao }>(null)
  const [concluindo, setConcluindo] = useState(false)
  const descanso = useDescanso()

  const indice = Math.max(0, sessao.exercicios.findIndex((e) => e.id === focoId))
  const item = sessao.exercicios[indice] as ExercicioDaSessao | undefined
  const total = sessao.exercicios.length
  const temSerie = sessao.exercicios.some((e) => e.series.length > 0)

  async function registrar(v: Parameters<typeof academia.registrar>[2]) {
    if (!item) return false
    const ok = await executar(() => academia.registrar(sessao.id, item.id, v))
    if (ok) descanso.iniciar(item.alvo?.descanso_s ?? DESCANSO_PADRAO_S)
    return ok
  }

  return (
    <>
      <CabecalhoPagina
        titulo={sessao.treino ?? 'Treino livre'}
        subtitulo={`Começou às ${formatarHora(sessao.iniciada_em)}`}
      />

      {/* Sem série não há nada a perder: cancelar é um toque, sem confirmação. */}
      {!temSerie && (
        <div className="mb-4 flex items-center gap-3 rounded-xl border border-border bg-surface-2 px-3 py-2 text-sm">
          <span className="flex-1 text-text-muted">Nenhuma série ainda. Começou sem querer?</span>
          <button
            type="button"
            className="font-semibold underline"
            disabled={ocupado}
            onClick={() => {
              descanso.parar()
              void executar(() => academia.descartar(sessao.id))
            }}
          >
            Cancelar treino
          </button>
        </div>
      )}

      <div className="grid gap-6 lg:grid-cols-[15rem_minmax(0,1fr)_17rem]">
        {/* Lista do treino: coluna no desktop, setas no celular. */}
        <nav aria-label="Exercícios do treino" className="hidden lg:block">
          <ListaDoTreino sessao={sessao} focoId={item?.id ?? null} aoEscolher={setFocoId} />
          <button type="button" className={`${botaoSecundario} mt-3 w-full`} onClick={() => setSeletor('adicionar')}>
            <Plus aria-hidden="true" className="size-5" />
            Adicionar exercício
          </button>
        </nav>

        <div className="flex min-w-0 flex-col gap-4">
          {total > 0 && (
            <div className="flex items-center justify-between lg:hidden">
              <button
                type="button"
                className="rounded-xl p-2 disabled:opacity-30"
                disabled={indice === 0}
                onClick={() => setFocoId(sessao.exercicios[indice - 1].id)}
                aria-label="Exercício anterior"
              >
                <ChevronLeft aria-hidden="true" className="size-6" />
              </button>
              <span className="numero text-sm text-text-muted">
                {indice + 1} de {total}
              </span>
              <button
                type="button"
                className="rounded-xl p-2 disabled:opacity-30"
                disabled={indice === total - 1}
                onClick={() => setFocoId(sessao.exercicios[indice + 1].id)}
                aria-label="Próximo exercício"
              >
                <ChevronRight aria-hidden="true" className="size-6" />
              </button>
            </div>
          )}

          {item ? (
            <ExercicioAtual
              key={item.id}
              item={item}
              ocupado={ocupado}
              aoRegistrar={registrar}
              aoCorrigir={(s, v) => executar(() => academia.corrigir(s.id, v))}
              aoApagar={(s) => void executar(() => academia.apagar(s.id))}
              aoTrocar={() => setSeletor({ trocar: item })}
            />
          ) : (
            <EstadoVazio Icone={Dumbbell} titulo="Treino sem exercícios" texto="Adicione o primeiro exercício para começar." />
          )}

          <button type="button" className={`${botaoSecundario} lg:hidden`} onClick={() => setSeletor('adicionar')}>
            <Plus aria-hidden="true" className="size-5" />
            Adicionar exercício
          </button>

          <TimerDescanso descanso={descanso} />

          {concluindo ? (
            <Concluir
              temSerie={temSerie}
              ocupado={ocupado}
              aoConcluir={(notas) => {
                descanso.parar()
                void executar(() => academia.concluir(sessao.id, notas))
              }}
              aoDescartar={() => {
                descanso.parar()
                void executar(() => academia.descartar(sessao.id))
              }}
              aoVoltar={() => setConcluindo(false)}
            />
          ) : (
            <button type="button" className={`${botaoSecundario} mt-4`} onClick={() => setConcluindo(true)}>
              <Flag aria-hidden="true" className="size-5" />
              Terminar treino
            </button>
          )}
        </div>

        {item && (
          <aside className="hidden lg:block">
            <UltimaVez item={item} />
          </aside>
        )}
      </div>

      {seletor && (
        <SeletorExercicio
          titulo={seletor === 'adicionar' ? 'Adicionar exercício' : `Trocar ${seletor.trocar.exercicio.nome}`}
          ignorar={seletor === 'adicionar' ? [] : [seletor.trocar.exercicio.id]}
          aoFechar={() => setSeletor(null)}
          aoEscolher={(ex) => {
            const alvo = seletor
            setSeletor(null)
            void executar(async () => {
              if (alvo === 'adicionar') {
                const novo = await academia.adicionar(sessao.id, ex.id)
                // Vai direto para o exercício que acabou de entrar.
                setFocoId(novo.sessao?.exercicios.at(-1)?.id ?? null)
                return novo
              }
              return academia.trocar(sessao.id, alvo.trocar.id, ex.id)
            })
          }}
        />
      )}
    </>
  )
}

function ListaDoTreino({
  sessao,
  focoId,
  aoEscolher,
}: {
  sessao: SessaoAtual
  focoId: number | null
  aoEscolher: (id: number) => void
}) {
  return (
    <ol className="flex flex-col gap-1">
      {sessao.exercicios.map((e) => {
        const meta = e.alvo?.series
        const feito = meta !== undefined && e.series.length >= meta
        return (
          <li key={e.id}>
            <button
              type="button"
              aria-current={e.id === focoId ? 'step' : undefined}
              onClick={() => aoEscolher(e.id)}
              className={`flex w-full items-center gap-2 rounded-xl px-3 py-2.5 text-left ${
                e.id === focoId ? 'bg-surface-2 font-semibold' : 'text-text-muted hover:bg-surface-2'
              }`}
            >
              <span className="min-w-0 flex-1 truncate">{e.exercicio.nome}</span>
              <span className={`numero text-sm ${feito ? 'text-forca' : ''}`}>
                {e.series.length}
                {meta !== undefined && `/${meta}`}
              </span>
            </button>
          </li>
        )
      })}
    </ol>
  )
}

function Concluir({
  temSerie,
  ocupado,
  aoConcluir,
  aoDescartar,
  aoVoltar,
}: {
  temSerie: boolean
  ocupado: boolean
  aoConcluir: (notas: string) => void
  aoDescartar: () => void
  aoVoltar: () => void
}) {
  const [notas, setNotas] = useState('')
  return (
    <div className="mt-4 flex flex-col gap-3 rounded-2xl border border-border bg-surface p-4">
      {temSerie ? (
        <>
          <p className="font-display font-semibold">Concluir o treino?</p>
          <label className="flex flex-col gap-1 text-sm font-medium">
            Notas (opcional)
            <textarea
              className={campo}
              rows={2}
              maxLength={2000}
              value={notas}
              onChange={(e) => setNotas(e.target.value)}
              placeholder="Como foi, dor, aparelho ocupado…"
            />
          </label>
          <div className="flex gap-2">
            <button type="button" className={`${botaoSecundario} flex-1`} onClick={aoVoltar}>
              Voltar
            </button>
            <button type="button" className={`${botao} flex-1`} disabled={ocupado} onClick={() => aoConcluir(notas)}>
              Concluir
            </button>
          </div>
        </>
      ) : (
        <>
          <p className="font-display font-semibold">Nenhuma série registrada</p>
          <p className="text-sm text-text-muted">Sem série, não há o que guardar: o treino é descartado.</p>
          <div className="flex gap-2">
            <button type="button" className={`${botaoSecundario} flex-1`} onClick={aoVoltar}>
              Voltar
            </button>
            <button type="button" className={`${botao} flex-1`} disabled={ocupado} onClick={aoDescartar}>
              Descartar treino
            </button>
          </div>
        </>
      )}
    </div>
  )
}

// O que o treino que acabou de terminar rendeu. Segundo treino do dia: sem XP, e a tela diz.
function ResumoConcluido({ concluido }: { concluido: NonNullable<Estado['concluido']> }) {
  const total = concluido.creditos.reduce((s, c) => s + c.xp, 0)
  return (
    <section role="status" aria-label="Treino concluído" className="rounded-2xl border border-xp bg-surface p-5">
      <p className="font-display text-lg font-semibold">Treino concluído</p>
      {total > 0 ? (
        <>
          <p className="numero mt-1 text-3xl font-bold text-xp">+{total} XP</p>
          <ul className="mt-2 text-sm text-text-muted">
            {concluido.creditos.map((c, i) => (
              <li key={i}>
                {nomeDoMotivo(c.motivo)}: <span className="numero">+{c.xp}</span>
              </li>
            ))}
          </ul>
        </>
      ) : (
        <p className="mt-1 text-sm text-text-muted">
          Já houve um treino hoje: este fica registrado, sem XP. O XP premia constância, não volume.
        </p>
      )}
      {concluido.recordes.length > 0 && (
        <div className="mt-3">
          <p className="text-sm font-semibold">Recordes pessoais</p>
          <ul className="text-sm">
            {concluido.recordes.map((r) => (
              <li key={r.exercicio_id}>
                {r.exercicio}: <span className="numero">{r.carga_kg !== null ? `${formatarNumero(r.carga_kg)} kg × ${r.reps}` : `${r.reps} reps`}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  )
}
