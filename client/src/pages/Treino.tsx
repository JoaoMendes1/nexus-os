import { AnimatePresence } from 'motion/react'
import { Check, ChevronLeft, ChevronRight, Dumbbell, Flag, Plus, SkipForward, Sun, Timer, WifiOff } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { academia } from '../academia/api'
import { useDescanso, DESCANSO_PADRAO_S } from '../academia/descanso'
import { Dica, ExercicioAtual, UltimaVez } from '../academia/ExercicioAtual'
import { ehErroDeRede, enfileirarSerieOffline, lerFilaOffline, salvarFilaOffline, type SerieNaFila } from '../academia/filaOffline'
import { formatarHora, gruposDe, listarGrupos } from '../academia/formato'
import { JuntarExercicio } from '../academia/JuntarExercicio'
import { apagarRascunho, lerRascunho } from '../academia/rascunhoObservacao'
import { OQueFaltou } from '../academia/OQueFaltou'
import { PularExercicio } from '../academia/PularExercicio'
import { ResultadoDoTreino } from '../academia/ResultadoDoTreino'
import { SeletorExercicio } from '../academia/SeletorExercicio'
import { TimerDescanso } from '../academia/TimerDescanso'
import { TrocasAprovadas } from '../academia/TrocasAprovadas'
import { TreinoDoDia } from '../academia/TreinoDoDia'
import type { Estado, Exercicio, ExercicioDaSessao, SessaoAtual } from '../academia/tipos'
import { ErroApi } from '../api/cliente'
import { mensagemDeErro } from '../auth/passkey'
import { Esqueleto } from '../components/movimento/Esqueleto'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { botao, botaoSecundario, campo } from '../components/ui/classes'
import { EstadoVazio } from '../components/ui/EstadoVazio'

function seriesValidas(e: ExercicioDaSessao): number {
  return e.series.filter((s) => !s.aquecimento).length
}

// Falta fazer: nem bateu as séries do plano, nem foi pulado.
function pendente(e: ExercicioDaSessao): boolean {
  return !e.pulado && seriesValidas(e) < (e.alvo?.series ?? 1)
}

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
          {!erro && <Esqueleto linhas={5} className="max-w-5xl" />}
        </>
      )}
      {estado && !estado.sessao && <SemTreino estado={estado} ocupado={ocupado} executar={executar} />}
      {estado?.sessao && (
        <TreinoAoVivo
          sessao={estado.sessao}
          ocupado={ocupado}
          executar={executar}
          aoErro={setErro}
          aoRecarregar={() => void executar(() => academia.estado())}
        />
      )}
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
  const feito = estado.feito ?? null
  const faltou = estado.reposicao && <OQueFaltou reposicao={estado.reposicao} />
  return (
    <>
      <CabecalhoPagina titulo="Treino" subtitulo={estado.proximo ? `Plano: ${estado.proximo.plano}` : undefined} />
      <div className={`cascata grid max-w-5xl items-start gap-4 ${feito ? 'lg:grid-cols-2' : ''}`}>
        {(feito || estado.concluido) && <ResultadoDoTreino feito={feito} concluido={estado.concluido} />}
        {/* Depois de treinar, o próximo treino vem antes do que faltou: é o que mais interessa. */}
        {!feito && faltou}
        <TreinoDoDia estado={estado} ocupado={ocupado} aoComecar={(id, como) => void executar(() => academia.comecar(id, como))} />
        {feito && faltou}
      </div>
    </>
  )
}

// Abre no exercício pedido (?exercicio=, que vem de um aviso do Progresso) ou no primeiro que
// ainda não bateu as séries válidas do plano.
function exercicioInicial(s: SessaoAtual, pedido: number): number | null {
  return (s.exercicios.find((e) => e.exercicio.id === pedido) ?? s.exercicios.find(pendente) ?? s.exercicios[0])?.id ?? null
}

function TreinoAoVivo({
  sessao,
  ocupado,
  executar,
  aoErro,
  aoRecarregar,
}: {
  sessao: SessaoAtual
  ocupado: boolean
  executar: Executar
  aoErro: (msg: string) => void
  aoRecarregar: () => void
}) {
  const [parametros] = useSearchParams()
  const [focoId, setFocoId] = useState<number | null>(() => exercicioInicial(sessao, Number(parametros.get('exercicio'))))
  const [seletor, setSeletor] = useState<null | 'adicionar' | { trocar: ExercicioDaSessao }>(null)
  const [verCatalogo, setVerCatalogo] = useState(false)
  const [pulando, setPulando] = useState<ExercicioDaSessao | null>(null)
  // `b` ainda não escolhido: a lista de exercícios abre antes.
  const [juntando, setJuntando] = useState<{ a: Exercicio; b?: Exercicio } | null>(null)
  const [concluindo, setConcluindo] = useState(false)
  const [telaAcesa, setTelaAcesa] = useState(false)
  const [filaOffline, setFilaOffline] = useState<SerieNaFila[]>(() => lerFilaOffline().filter((f) => f.sessao === sessao.id))
  const wakeLockRef = useRef<{ release: () => Promise<void> } | null>(null)
  const faixaRef = useRef<HTMLDivElement>(null)
  const descanso = useDescanso()

  // Screen Wake Lock opcional: mantém a tela acesa durante o treino no celular e reativa ao
  // voltar de outro app (o navegador solta o bloqueio quando a aba perde foco).
  useEffect(() => {
    let ativo = true
    async function aplicar() {
      const nav = navigator as unknown as { wakeLock?: { request: (t: string) => Promise<{ release: () => Promise<void> }> } }
      if (!telaAcesa) {
        if (wakeLockRef.current) {
          await wakeLockRef.current.release().catch(() => undefined)
          wakeLockRef.current = null
        }
        return
      }
      if (nav.wakeLock && document.visibilityState === 'visible') {
        try {
          const lock = await nav.wakeLock.request('screen')
          if (ativo) wakeLockRef.current = lock
          else await lock.release().catch(() => undefined)
        } catch {
          if (ativo) setTelaAcesa(false)
        }
      }
    }
    const aoVoltar = () => {
      if (document.visibilityState === 'visible' && telaAcesa) void aplicar()
    }
    void aplicar()
    document.addEventListener('visibilitychange', aoVoltar)
    return () => {
      ativo = false
      document.removeEventListener('visibilitychange', aoVoltar)
      if (wakeLockRef.current) {
        void wakeLockRef.current.release().catch(() => undefined)
        wakeLockRef.current = null
      }
    }
  }, [telaAcesa])

  // Sincroniza a fila offline assim que a conexão volta. Erros não-rede mantêm a série na fila
  // e avisam o usuário, em vez de descartá-la silenciosamente.
  const sincronizarFila = useCallback(async () => {
    const pendentes = lerFilaOffline()
    if (pendentes.length === 0) return { pendentes: 0 }
    const restantes: SerieNaFila[] = []
    let mudou = false
    let erroSync: string | undefined
    for (let i = 0; i < pendentes.length; i++) {
      const s = pendentes[i]
      try {
        await academia.registrar(s.sessao, s.item, s.valores)
        mudou = true
      } catch (err) {
        if (ehErroDeRede(err)) {
          restantes.push(...pendentes.slice(i))
          break
        }
        erroSync ??= mensagemDeErro(err)
        restantes.push(s)
      }
    }
    salvarFilaOffline(restantes)
    const destaSessao = restantes.filter((f) => f.sessao === sessao.id)
    setFilaOffline(destaSessao)
    if (erroSync) aoErro(erroSync)
    if (mudou) aoRecarregar()
    return { pendentes: destaSessao.length, erro: erroSync }
  }, [sessao.id, aoErro, aoRecarregar])

  useEffect(() => {
    const onOnline = () => void sincronizarFila()
    window.addEventListener('online', onOnline)
    if (navigator.onLine && lerFilaOffline().length > 0) {
      void sincronizarFila()
    }
    return () => window.removeEventListener('online', onOnline)
  }, [sincronizarFila])

  const indice = Math.max(0, sessao.exercicios.findIndex((e) => e.id === focoId))
  const item = sessao.exercicios[indice] as ExercicioDaSessao | undefined
  const total = sessao.exercicios.length
  // Traz o exercício em foco para dentro da faixa, sem mexer na rolagem da página.
  useEffect(() => {
    const faixa = faixaRef.current
    const chip = faixa?.children[indice] as HTMLElement | undefined
    if (faixa && chip) faixa.scrollLeft = chip.offsetLeft - (faixa.clientWidth - chip.offsetWidth) / 2
  }, [indice])
  const temSerie = sessao.exercicios.some((e) => e.series.length > 0)
  const temObservacao = sessao.exercicios.some((e) => e.observacao)

  async function registrar(v: Parameters<typeof academia.registrar>[2]) {
    if (!item) return false
    try {
      const novoEstado = await academia.registrar(sessao.id, item.id, v)
      await executar(async () => novoEstado)
      if (!v.aquecimento) descanso.iniciar(item.alvo?.descanso_s ?? DESCANSO_PADRAO_S)
      return true
    } catch (err) {
      if (ehErroDeRede(err)) {
        const atual = enfileirarSerieOffline(sessao.id, item.id, v)
        setFilaOffline(atual.filter((f) => f.sessao === sessao.id))
        if (!v.aquecimento) descanso.iniciar(item.alvo?.descanso_s ?? DESCANSO_PADRAO_S)
        return true
      }
      await executar(async () => {
        throw err
      })
      return false
    }
  }

  // Só quem tem substitutos aprovados passa pelo painel curto; os outros vão direto ao catálogo.
  const trocando = seletor && seletor !== 'adicionar' && seletor.trocar.trocas?.length ? seletor.trocar : null

  const grupos = gruposDe(sessao.exercicios.map((e) => e.exercicio))
  const titulo = grupos.length > 0 ? capitalizar(listarGrupos(grupos)) : (sessao.treino ?? 'Treino livre')
  const feitos = sessao.exercicios.filter((e) => seriesValidas(e) >= (e.alvo?.series ?? 1)).length
  const pulados = sessao.exercicios.filter((e) => e.pulado).length
  const agora = useAgora(30_000)

  // Pulou ou tirou: vai para o próximo que falta, dando a volta se for preciso.
  function sair(alvo: ExercicioDaSessao, acao: () => Promise<Estado>) {
    setPulando(null)
    void executar(async () => {
      const novo = await acao()
      const lista = novo.sessao?.exercicios ?? []
      const i = lista.findIndex((e) => e.id === alvo.id)
      const proximo = [...lista.slice(i + 1), ...lista.slice(0, i)].find(pendente)
      if (proximo) setFocoId(proximo.id)
      return novo
    })
  }

  // Sincroniza séries offline e observações em rascunho antes de fechar: depois de concluído,
  // não dá mais para enviar séries da sessão ou anotar no exercício.
  async function concluir(notas: string) {
    if (lerFilaOffline().some((f) => f.sessao === sessao.id)) {
      const { pendentes, erro } = await sincronizarFila()
      if (pendentes > 0) {
        throw new ErroApi(0, erro ?? 'Ainda há séries guardadas offline. Sincronize antes de concluir o treino.')
      }
    }
    for (const e of sessao.exercicios) {
      const rascunho = lerRascunho(e.id)
      if (rascunho === null) continue
      await academia.observar(sessao.id, e.id, rascunho)
      apagarRascunho(e.id)
    }
    return academia.concluir(sessao.id, notas)
  }

  const proximoPendente = item
    ? (() => {
        const lista = sessao.exercicios
        const alvo = [...lista.slice(indice + 1), ...lista.slice(0, indice)].find(pendente)
        return alvo ? { nome: alvo.exercicio.nome, ir: () => setFocoId(alvo.id) } : null
      })()
    : null

  const minutos = Math.max(0, Math.round((agora - new Date(sessao.iniciada_em).getTime()) / 60_000))

  return (
    <>
      <CabecalhoPagina
        titulo={titulo}
        subtitulo={`${sessao.treino && grupos.length > 0 ? `${sessao.treino} · ` : ''}começou às ${formatarHora(sessao.iniciada_em)} · ${minutos} min`}
        acao={
          <div className="flex items-center gap-2">
            {!descanso.ativo && item && (
              <button
                type="button"
                onClick={() => descanso.iniciar(item.alvo?.descanso_s ?? DESCANSO_PADRAO_S)}
                className="inline-flex items-center gap-1.5 rounded-xl border border-border bg-surface-2 px-3 py-2 text-xs font-semibold text-text-muted hover:text-text xl:hidden"
              >
                <Timer aria-hidden="true" className="size-4 text-disciplina" />
                Descanso
              </button>
            )}
            {'wakeLock' in navigator && (
              <button
                type="button"
                aria-pressed={telaAcesa}
                onClick={() => setTelaAcesa((v) => !v)}
                className={`inline-flex items-center gap-1.5 rounded-xl border px-3 py-2 text-xs font-semibold ${
                  telaAcesa ? 'border-xp bg-xp/15 text-xp' : 'border-border bg-surface-2 text-text-muted'
                }`}
              >
                <Sun aria-hidden="true" className="size-4" />
                {telaAcesa ? 'Tela acesa' : 'Manter tela'}
              </button>
            )}
            {!concluindo && (
              <button type="button" className={`${botaoSecundario} hidden lg:flex`} onClick={() => setConcluindo(true)}>
                <Flag aria-hidden="true" className="size-5" />
                Terminar treino
              </button>
            )}
          </div>
        }
      />

      {filaOffline.length > 0 && (
        <div className="mb-4 flex items-center justify-between gap-2 rounded-xl border border-xp/50 bg-surface-2 px-3 py-2 text-xs">
          <span className="flex items-center gap-2 text-text">
            <WifiOff aria-hidden="true" className="size-4 shrink-0 text-xp" />
            {filaOffline.length} série(s) guardada(s) offline — sincronizam automaticamente ao reconectar.
          </span>
          <button type="button" onClick={() => void sincronizarFila()} className="font-semibold text-xp underline">
            Tentar agora
          </button>
        </div>
      )}

      {/* Sem série nem observação não há nada a perder: cancelar é um toque, sem confirmação. */}
      {!temSerie && !temObservacao && filaOffline.length === 0 && (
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

      {concluindo && (
        <div className="mb-4">
          <Concluir
            temSerie={temSerie || filaOffline.length > 0}
            faltando={sessao.exercicios.filter((e) => !e.tirado && seriesValidas(e) < (e.alvo?.series ?? 1)).map((e) => e.exercicio.nome)}
            ocupado={ocupado}
            aoConcluir={(notas) => {
              descanso.parar()
              void executar(() => concluir(notas))
            }}
            aoDescartar={() => {
              descanso.parar()
              void executar(() => academia.descartar(sessao.id))
            }}
            aoVoltar={() => setConcluindo(false)}
          />
        </div>
      )}

      <div className="grid items-start gap-4 lg:grid-cols-[16rem_minmax(0,1fr)] xl:grid-cols-[17rem_minmax(0,1fr)_20rem]">
        <nav aria-label="Exercícios do treino" className="hidden rounded-2xl border border-border bg-surface p-2 lg:sticky lg:top-6 lg:block">
          <p className="px-2 pt-2 pb-1 text-xs font-semibold tracking-wider text-text-muted uppercase">
            Exercícios · {feitos} de {total} {feitos === 1 ? 'feito' : 'feitos'}
            {pulados > 0 && ` · ${pulados} ${pulados === 1 ? 'pulado' : 'pulados'}`}
          </p>
          <ListaDoTreino sessao={sessao} focoId={item?.id ?? null} aoEscolher={setFocoId} />
          <button
            type="button"
            className="mt-1 flex w-full items-center gap-2 rounded-xl px-3 py-2.5 text-sm text-text-muted hover:bg-surface-2"
            onClick={() => setSeletor('adicionar')}
          >
            <Plus aria-hidden="true" className="size-4" />
            Adicionar exercício
          </button>
        </nav>

        <div className="flex min-w-0 flex-col gap-4">
          {/* `contents`: a barra gruda no topo durante a coluna inteira, não só dentro da div. */}
          <div className="contents xl:hidden">
            <TimerDescanso descanso={descanso} />
          </div>

          {/* No celular: chips clicáveis em linha para pular direto quando um aparelho está ocupado */}
          {total > 0 && (
            <div className="lg:hidden space-y-2">
              <p className="text-xs text-text-muted">
                Exercício{' '}
                <strong className="text-text">
                  {indice + 1} de {total}
                </strong>{' '}
                · toque para ir direto a um
              </p>
              <div ref={faixaRef} className="sem-barra relative flex gap-1.5 overflow-x-auto pb-1">
                {sessao.exercicios.map((e, i) => {
                  const concluido = seriesValidas(e) >= (e.alvo?.series ?? 1)
                  const ativo = i === indice
                  return (
                    <button
                      key={e.id}
                      type="button"
                      onClick={() => setFocoId(e.id)}
                      aria-current={ativo ? 'step' : undefined}
                      className={`inline-flex shrink-0 items-center gap-1.5 rounded-xl border px-3 py-1.5 text-xs font-semibold transition-colors ${
                        ativo
                          ? 'border-xp bg-xp text-bg'
                          : concluido
                            ? 'border-riqueza/40 bg-surface-2 text-text'
                            : 'border-border bg-surface text-text-muted'
                      }`}
                    >
                      <span className="numero">{i + 1}</span>
                      <span className={`max-w-28 truncate ${e.pulado ? 'line-through' : ''}`}>{e.exercicio.nome}</span>
                      {e.pulado && <span className="sr-only">(pulado)</span>}
                      {!e.pulado && concluido && <Check aria-hidden="true" className="size-3.5 shrink-0" />}
                    </button>
                  )
                })}
              </div>
            </div>
          )}

          {item ? (
            <ExercicioAtual
              // Trocar por outro exercício ou juntar dois recomeça o formulário: o peso sugerido muda.
              key={`${item.id}-${item.exercicio.id}-${item.ultima_vez?.data ?? ''}`}
              item={item}
              ocupado={ocupado}
              seriesOffline={filaOffline.filter((f) => f.item === item.id)}
              proximoPendente={proximoPendente}
              aoRegistrar={registrar}
              aoCorrigir={(s, v) => executar(() => academia.corrigir(s.id, v))}
              aoApagar={(s) => void executar(() => academia.apagar(s.id))}
              aoTrocar={() => {
                setVerCatalogo(false)
                setSeletor({ trocar: item })
              }}
              aoTrocarPor={(id) => void executar(() => academia.trocar(sessao.id, item.id, id))}
              aoPular={() => setPulando(item)}
              aoDesfazerPulo={() => void executar(() => academia.desfazerPulo(sessao.id, item.id))}
              aoDecidirExcesso={(tirar) => {
                const acao = () => academia.decidirExcesso(sessao.id, item.id, tirar)
                if (tirar) sair(item, acao)
                else void executar(acao)
              }}
              aoObservar={(texto) => executar(() => academia.observar(sessao.id, item.id, texto))}
              aoJuntar={(outro) => setJuntando({ a: item.exercicio, b: outro })}
              aoAtualizarExercicio={() => aoRecarregar()}
            />
          ) : (
            <EstadoVazio Icone={Dumbbell} titulo="Treino sem exercícios" texto="Adicione o primeiro exercício para começar." />
          )}

          {total > 0 && (
            <div className="flex gap-2 lg:hidden">
              <button
                type="button"
                className={`${botaoSecundario} flex-1`}
                disabled={indice === 0}
                onClick={() => setFocoId(sessao.exercicios[indice - 1].id)}
              >
                <ChevronLeft aria-hidden="true" className="size-5" />
                Anterior
              </button>
              <button
                type="button"
                className={`${botaoSecundario} flex-1`}
                disabled={indice === total - 1}
                onClick={() => setFocoId(sessao.exercicios[indice + 1].id)}
              >
                Próximo
                <ChevronRight aria-hidden="true" className="size-5" />
              </button>
            </div>
          )}

          <button type="button" className={`${botaoSecundario} lg:hidden`} onClick={() => setSeletor('adicionar')}>
            <Plus aria-hidden="true" className="size-5" />
            Adicionar exercício
          </button>

          {!concluindo && (
            <button type="button" className={`${botaoSecundario} lg:hidden`} onClick={() => setConcluindo(true)}>
              <Flag aria-hidden="true" className="size-5" />
              Terminar treino
            </button>
          )}

          {/* Entre 1024 e 1280 px não há terceira coluna: dica e última vez vão abaixo. */}
          {item && (
            <div className="hidden flex-col gap-4 lg:flex xl:hidden">
              <Dica item={item} />
              <UltimaVez item={item} />
            </div>
          )}
        </div>

        {item && (
          <aside className="hidden flex-col gap-4 xl:sticky xl:top-6 xl:flex">
            <TimerDescanso descanso={descanso} variante="cartao" padraoS={item.alvo?.descanso_s ?? DESCANSO_PADRAO_S} />
            <Dica item={item} />
            <UltimaVez item={item} />
          </aside>
        )}
      </div>

      <AnimatePresence>
      {trocando && !verCatalogo && (
        <TrocasAprovadas
          nome={trocando.exercicio.nome}
          trocas={trocando.trocas ?? []}
          ocupado={ocupado}
          aoEscolher={(t) => {
            setSeletor(null)
            void executar(() =>
              t.exercicio_id === null
                ? academia.trocarPorAprovado(sessao.id, trocando.id, t.nome)
                : academia.trocar(sessao.id, trocando.id, t.exercicio_id),
            )
          }}
          aoVerTodos={() => setVerCatalogo(true)}
          aoFechar={() => setSeletor(null)}
        />
      )}
      {seletor && (!trocando || verCatalogo) && (
        <SeletorExercicio
          titulo={seletor === 'adicionar' ? 'Adicionar exercício' : `Trocar ${seletor.trocar.exercicio.nome}`}
          ignorar={seletor === 'adicionar' ? [] : [seletor.trocar.exercicio.id]}
          grupoPreferido={seletor === 'adicionar' ? undefined : seletor.trocar.exercicio.grupo}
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
      {pulando && (
        <PularExercicio
          nome={pulando.exercicio.nome}
          temSerie={pulando.series.length > 0}
          aoPular={(motivo) => sair(pulando, () => academia.pular(sessao.id, pulando.id, motivo))}
          aoFechar={() => setPulando(null)}
        />
      )}
      {juntando && !juntando.b && (
        <SeletorExercicio
          titulo={`Qual é o mesmo que ${juntando.a.nome}?`}
          ignorar={[juntando.a.id]}
          grupoPreferido={juntando.a.grupo}
          aoFechar={() => setJuntando(null)}
          aoEscolher={(ex) => setJuntando({ a: juntando.a, b: ex })}
        />
      )}
      {juntando?.b && (
        <JuntarExercicio
          a={juntando.a}
          b={juntando.b}
          ocupado={ocupado}
          aoFechar={() => setJuntando(null)}
          aoJuntar={(sai, fica) => {
            setJuntando(null)
            void executar(() => academia.juntar(sai.id, fica.id))
          }}
        />
      )}
      </AnimatePresence>
    </>
  )
}

// O relógio da tela, atualizado de tempos em tempos (para "começou há N min").
function useAgora(intervaloMs: number): number {
  const [agora, setAgora] = useState(() => Date.now())
  useEffect(() => {
    const id = setInterval(() => setAgora(Date.now()), intervaloMs)
    return () => clearInterval(id)
  }, [intervaloMs])
  return agora
}

function capitalizar(t: string): string {
  return t.charAt(0).toUpperCase() + t.slice(1)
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
    <ol className="flex flex-col gap-0.5">
      {sessao.exercicios.map((e, i) => {
        const meta = e.alvo?.series ?? 1
        const validas = seriesValidas(e)
        const feito = !e.pulado && validas >= meta
        const atual = e.id === focoId
        return (
          <li key={e.id}>
            <button
              type="button"
              aria-current={atual ? 'step' : undefined}
              onClick={() => aoEscolher(e.id)}
              className={`flex w-full items-center gap-3 rounded-xl px-2 py-2 text-left text-sm ${
                atual ? 'bg-[color-mix(in_srgb,var(--color-xp)_12%,transparent)] font-semibold' : 'hover:bg-surface-2'
              }`}
            >
              <span
                aria-hidden="true"
                className={`numero flex size-7 shrink-0 items-center justify-center rounded-lg text-xs font-bold ${
                  feito ? 'bg-riqueza text-bg' : atual ? 'bg-xp text-bg' : 'bg-surface-2 text-text-muted'
                }`}
              >
                {feito ? <Check className="size-4" /> : e.pulado ? <SkipForward className="size-4" /> : i + 1}
              </span>
              <span className={`min-w-0 flex-1 ${e.pulado ? 'text-text-muted line-through' : ''}`}>{e.exercicio.nome}</span>
              <span className="sr-only">
                {e.pulado ? 'pulado, ' : ''}
                {validas} de {meta} séries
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
  faltando,
  ocupado,
  aoConcluir,
  aoDescartar,
  aoVoltar,
}: {
  temSerie: boolean
  faltando: string[]
  ocupado: boolean
  aoConcluir: (notas: string) => void
  aoDescartar: () => void
  aoVoltar: () => void
}) {
  const [notas, setNotas] = useState('')
  return (
    <div className="flex flex-col gap-3 rounded-2xl border border-xp bg-surface p-4">
      {temSerie ? (
        <>
          <p className="font-display font-semibold">Concluir o treino?</p>
          {faltando.length > 0 && (
            <p className="text-sm">
              <strong>{faltando.length === 1 ? 'Falta terminar 1 exercício' : `Falta terminar ${faltando.length} exercícios`}:</strong>{' '}
              {faltando.join(', ')}. Pode concluir: eu digo em seguida o que vale repor.
            </p>
          )}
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
