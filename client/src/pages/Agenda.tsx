import { Activity, Bike, CalendarDays, Check, ChevronLeft, ChevronRight, Dumbbell, Flame, Footprints, Moon, NotebookPen, Pencil, Plus, StickyNote, Trash2, Waves, X, type LucideIcon } from 'lucide-react'
import { SegurarParaConfirmar } from '../components/movimento/SegurarParaConfirmar'
import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { lerDia } from '../academia/formato'
import { agenda as apiAgenda, detalheDoCardio, duracao, nomeDoCardio, nomeDoMes, outroMes, TIPOS_DE_CARDIO } from '../agenda/api'
import { EscolherEsforco } from '../agenda/Esforco'
import type { Agenda as TipoAgenda, DiaDaAgenda, Esforco, EstadoDoDia, TipoDeCardio } from '../agenda/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { botao, botaoSecundario, campo } from '../components/ui/classes'

const DIAS = ['Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb', 'Dom']

// Aparência de cada estado. Só tokens: a cor vem do tema.
const ESTILO: Record<EstadoDoDia, { celula: string; texto: string; Icone: LucideIcon | null; nome: string }> = {
  feito: {
    celula: 'border-[color-mix(in_srgb,var(--color-forca)_45%,transparent)] bg-[color-mix(in_srgb,var(--color-forca)_14%,var(--color-surface))]',
    texto: 'text-forca',
    Icone: Check,
    nome: 'Feito',
  },
  atividade: {
    celula: 'border-[color-mix(in_srgb,var(--color-riqueza)_40%,transparent)] bg-[color-mix(in_srgb,var(--color-riqueza)_12%,var(--color-surface))]',
    texto: 'text-riqueza',
    Icone: Activity,
    nome: 'Atividade',
  },
  previsto: {
    celula: 'border-dashed border-[color-mix(in_srgb,var(--color-xp)_55%,transparent)] bg-surface',
    texto: 'text-xp',
    Icone: Dumbbell,
    nome: 'Previsto',
  },
  descanso: {
    celula: 'border-[color-mix(in_srgb,var(--color-disciplina)_40%,transparent)] bg-[color-mix(in_srgb,var(--color-disciplina)_12%,var(--color-surface))]',
    texto: 'text-disciplina',
    Icone: Moon,
    nome: 'Descanso',
  },
  faltou: {
    celula: 'border-border bg-surface-2',
    texto: 'text-text-muted',
    Icone: X,
    nome: 'Faltou',
  },
  vazio: { celula: 'border-transparent bg-transparent', texto: 'text-text-muted', Icone: null, nome: '' },
}

function IconeAtividade({ tipo, className }: { tipo?: TipoDeCardio; className: string }) {
  if (tipo === 'bicicleta') return <Bike aria-hidden="true" className={className} />
  if (tipo === 'corrida' || tipo === 'corrida_praia' || tipo === 'caminhada') return <Footprints aria-hidden="true" className={className} />
  if (tipo === 'natacao' || tipo === 'remo') return <Waves aria-hidden="true" className={className} />
  if (
    tipo === 'futebol' ||
    tipo === 'futevolei' ||
    tipo === 'volei' ||
    tipo === 'volei_praia' ||
    tipo === 'basquete' ||
    tipo === 'tenis' ||
    tipo === 'beach_tennis' ||
    tipo === 'luta'
  ) {
    return <Flame aria-hidden="true" className={className} />
  }
  return <Activity aria-hidden="true" className={className} />
}

function IconeDoDia({ dia, className }: { dia: DiaDaAgenda; className: string }) {
  if (dia.estado === 'atividade') return <IconeAtividade tipo={dia.cardio[0]?.tipo} className={className} />
  const Icone = ESTILO[dia.estado].Icone
  return Icone ? <Icone aria-hidden="true" className={className} /> : null
}

// Treino sem plano num dia que também tem treino do plano é exercício avulso (abdominal de
// manhã no dia do Pull B); sozinho, é treino livre.
function nomeDoTreino(t: DiaDaAgenda['treinos'][number], d: DiaDaAgenda): string {
  if (t.treino) return t.treino
  return d.treinos.some((o) => o.treino) ? 'Avulsos' : 'Treino livre'
}

// O que a célula escreve: o treino feito ou previsto, ou o nome do estado.
function rotuloDoDia(d: DiaDaAgenda): string {
  if (d.estado === 'feito') {
    const nomes = d.treinos.map((t) => nomeDoTreino(t, d))
    return nomes.length > 1 ? `${nomes[0]} +${nomes.length - 1}` : nomes[0]
  }
  if (d.estado === 'atividade') {
    const nomes = d.cardio.map((c) => nomeDoCardio(c))
    return nomes.length > 1 ? `${nomes[0]} +${nomes.length - 1}` : nomes[0]
  }
  if (d.estado === 'previsto') return d.previsto ?? ''
  if (d.estado === 'descanso') return d.descanso?.motivo ?? 'Descanso'
  return ESTILO[d.estado].nome
}

function soIconeNoCelular(d: DiaDaAgenda): boolean {
  return d.estado === 'faltou' || d.estado === 'atividade' || (d.estado === 'descanso' && !d.descanso?.motivo)
}

function dataPorExtenso(data: string): string {
  const texto = lerDia(data).toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long' })
  return texto.charAt(0).toUpperCase() + texto.slice(1)
}

export function Agenda() {
  const [mes, setMes] = useState<string | null>(null)
  const [dados, setDados] = useState<TipoAgenda | null>(null)
  const [escolhido, setEscolhido] = useState<string | null>(null)
  const [erro, setErro] = useState('')

  // Põe na tela o mês que chegou e mantém o dia escolhido se ele está no grid; senão, hoje
  // ou o dia 1.
  const aplicar = useCallback((a: TipoAgenda) => {
    setErro('')
    setDados(a)
    setMes(a.mes)
    setEscolhido((atual) =>
      atual && a.dias.some((d) => d.data === atual)
        ? atual
        : (a.dias.find((d) => d.hoje)?.data ?? a.dias.find((d) => d.do_mes)?.data ?? null),
    )
  }, [])

  const carregar = useCallback(
    (alvo: string | null) => {
      apiAgenda
        .doMes(alvo ?? undefined)
        .then(aplicar)
        .catch((e: unknown) => setErro(mensagemDeErro(e)))
    },
    [aplicar],
  )

  useEffect(() => {
    apiAgenda
      .doMes()
      .then(aplicar)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [aplicar])

  // No celular o detalhe fica embaixo do mês: rola até ele, senão o toque parece não fazer nada.
  function escolher(data: string) {
    setEscolhido(data)
    if (window.matchMedia?.('(max-width: 1023px)').matches) {
      requestAnimationFrame(() => document.getElementById('detalhe-do-dia')?.scrollIntoView?.({ behavior: 'smooth', block: 'start' }))
    }
  }

  const dia = dados?.dias.find((d) => d.data === escolhido) ?? null

  return (
    <div>
      <CabecalhoPagina titulo="Agenda" subtitulo="O que você treinou e o que vem pela frente." />
      {erro && (
        <p role="alert" className="mb-4 rounded-xl border border-forca px-4 py-3 text-sm">
          {erro}
        </p>
      )}
      {!dados ? (
        !erro && <Cartao>Carregando…</Cartao>
      ) : (
        <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_22rem]">
          <Cartao>
            <div className="mb-4 flex items-center gap-2">
              <button
                type="button"
                onClick={() => mes && carregar(outroMes(mes, -1))}
                className="flex size-10 items-center justify-center rounded-xl border border-border bg-surface-2"
                aria-label="Mês anterior"
              >
                <ChevronLeft aria-hidden="true" className="size-5" />
              </button>
              <h2 className="flex-1 text-center font-display text-xl font-bold tracking-wide" aria-live="polite">
                {nomeDoMes(dados.mes)}
              </h2>
              <button
                type="button"
                onClick={() => mes && carregar(outroMes(mes, 1))}
                className="flex size-10 items-center justify-center rounded-xl border border-border bg-surface-2"
                aria-label="Próximo mês"
              >
                <ChevronRight aria-hidden="true" className="size-5" />
              </button>
              {dados.mes !== dados.hoje.slice(0, 7) && (
                <button
                  type="button"
                  onClick={() => {
                    setEscolhido(dados.hoje)
                    carregar(dados.hoje.slice(0, 7))
                  }}
                  className="rounded-xl border border-border bg-surface-2 px-3 py-2 text-sm font-semibold"
                >
                  Hoje
                </button>
              )}
            </div>

            <Resumo resumo={dados.resumo} />

            <div role="grid" aria-label={`Agenda de ${nomeDoMes(dados.mes)}`} className="mt-4">
              <div role="row" className="mb-1.5 grid grid-cols-7 gap-1 text-center text-xs font-semibold text-text-muted sm:gap-1.5">
                {DIAS.map((d) => (
                  <span key={d} role="columnheader">
                    {d}
                  </span>
                ))}
              </div>
              {semanas(dados.dias).map((semana) => (
                <div role="row" key={semana[0].data} className="mb-1 grid grid-cols-7 gap-1 sm:mb-1.5 sm:gap-1.5">
                  {semana.map((d) => (
                    <Celula key={d.data} dia={d} escolhido={d.data === escolhido} aoEscolher={() => escolher(d.data)} />
                  ))}
                </div>
              ))}
            </div>

            <Legenda />
          </Cartao>

          {dia && (
            <div className="lg:sticky lg:top-6">
              <Detalhe key={dia.data} dia={dia} hoje={dados.hoje} aoMudar={() => carregar(mes)} />
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function semanas(dias: DiaDaAgenda[]): DiaDaAgenda[][] {
  const lista: DiaDaAgenda[][] = []
  for (let i = 0; i < dias.length; i += 7) lista.push(dias.slice(i, i + 7))
  return lista
}

function Resumo({ resumo }: { resumo: TipoAgenda['resumo'] }) {
  const itens = [
    { valor: resumo.feitos, rotulo: resumo.feitos === 1 ? 'treino feito' : 'treinos feitos', cor: 'text-forca' },
    { valor: resumo.atividades, rotulo: resumo.atividades === 1 ? 'atividade' : 'atividades', cor: 'text-riqueza' },
    { valor: resumo.faltas, rotulo: resumo.faltas === 1 ? 'falta' : 'faltas', cor: 'text-text' },
    { valor: resumo.descansos, rotulo: resumo.descansos === 1 ? 'descanso' : 'descansos', cor: 'text-disciplina' },
    { valor: resumo.previstos, rotulo: resumo.previstos === 1 ? 'previsto' : 'previstos', cor: 'text-xp' },
  ]
  return (
    <dl className="grid grid-cols-5 gap-1.5 text-center sm:gap-2">
      {itens.map((i) => (
        <div key={i.rotulo} className="rounded-xl bg-surface-2 px-1 py-2">
          <dt className="sr-only">{i.rotulo}</dt>
          <dd>
            <span className={`numero block text-xl font-semibold ${i.cor}`}>{i.valor}</span>
            <span aria-hidden="true" className="block text-[11px] leading-tight text-text-muted sm:text-xs">
              {i.rotulo}
            </span>
          </dd>
        </div>
      ))}
    </dl>
  )
}

function Celula({ dia, escolhido, aoEscolher }: { dia: DiaDaAgenda; escolhido: boolean; aoEscolher: () => void }) {
  const estilo = ESTILO[dia.estado]
  const numero = Number(dia.data.slice(8))
  const rotulo = rotuloDoDia(dia)
  const temIcone = dia.estado === 'atividade' || estilo.Icone !== null
  return (
    <button
      type="button"
      role="gridcell"
      aria-selected={escolhido}
      aria-label={`${dataPorExtenso(dia.data)}${dia.hoje ? ' (hoje)' : ''}: ${estilo.nome ? `${estilo.nome}${rotulo !== estilo.nome ? `, ${rotulo}` : ''}` : 'sem nada'}`}
      onClick={aoEscolher}
      className={`flex h-16 min-w-0 flex-col items-start justify-between rounded-xl border px-1 py-1.5 text-left transition-colors sm:h-20 sm:p-2 lg:h-24 ${estilo.celula} ${
        dia.do_mes ? '' : 'opacity-45'
      } ${dia.hoje ? 'ring-2 ring-xp' : ''} ${escolhido ? 'outline-2 outline-offset-2 outline-text' : ''}`}
    >
      <span className="flex w-full items-center justify-between gap-1">
        <span
          className={`numero text-xs sm:text-sm ${
            dia.hoje ? 'flex size-5 items-center justify-center rounded-full bg-xp font-bold text-bg sm:size-6' : 'font-semibold'
          }`}
        >
          {numero}
        </span>
        <IconeDoDia dia={dia} className={`hidden size-3.5 shrink-0 sm:block ${estilo.texto}`} />
      </span>
      {/* No celular a célula é estreita: o nome do treino quebra em duas linhas ("Push" / "A"),
          e faltou, cardio ou descanso sem motivo viram só o ícone. */}
      {dia.estado !== 'vazio' &&
        (soIconeNoCelular(dia) && temIcone ? (
          <>
            <IconeDoDia dia={dia} className={`size-4 sm:hidden ${estilo.texto}`} />
            <span className={`hidden w-full text-xs leading-tight font-semibold sm:line-clamp-2 ${estilo.texto}`}>{rotulo}</span>
          </>
        ) : (
          <span className={`line-clamp-2 w-full text-[10px] leading-tight font-semibold break-words sm:text-xs ${estilo.texto}`}>
            {rotulo}
          </span>
        ))}
    </button>
  )
}

function Legenda() {
  const itens: EstadoDoDia[] = ['feito', 'atividade', 'previsto', 'descanso', 'faltou']
  return (
    <ul className="mt-4 flex flex-wrap gap-x-4 gap-y-2 text-xs text-text-muted" aria-label="Legenda">
      {itens.map((e) => (
        <li key={e} className="flex items-center gap-1.5">
          <span aria-hidden="true" className={`size-3.5 rounded border ${ESTILO[e].celula}`} />
          {ESTILO[e].nome}
        </li>
      ))}
      <li className="flex items-center gap-1.5">
        <span aria-hidden="true" className="size-3.5 rounded ring-2 ring-xp" />
        Hoje
      </li>
    </ul>
  )
}

function Detalhe({ dia, hoje, aoMudar }: { dia: DiaDaAgenda; hoje: string; aoMudar: () => void }) {
  const estilo = ESTILO[dia.estado]
  // Descanso se marca em dia que faltou, em dia previsto, hoje, ou se desmarca onde já há.
  // Dia com atividade (cardio ou outra) já é descanso ativo: não precisa marcar.
  const podeDescansar =
    dia.estado === 'faltou' || dia.estado === 'previsto' || dia.estado === 'descanso' || (dia.hoje && dia.estado !== 'feito' && dia.estado !== 'atividade')
  // Atividade e treino se registram de hoje para trás (comparar AAAA-MM-DD como texto basta).
  const passouOuHoje = dia.data <= hoje
  // A folga da semana é suposta pelo app: se houve treino, tem de dar para registrar.
  const semTreinoRegistrado = dia.estado === 'faltou' || dia.estado === 'atividade' || dia.descanso?.da_semana === true
  return (
    <Cartao id="detalhe-do-dia" titulo={dia.hoje ? 'Hoje' : 'Dia escolhido'} className="scroll-mt-4">
      <p className="font-display text-xl font-bold tracking-wide">{dataPorExtenso(dia.data)}</p>
      {estilo.nome && (
        <p className={`mt-1 flex items-center gap-1.5 text-sm font-semibold ${estilo.texto}`}>
          <IconeDoDia dia={dia} className="size-4" />
          {estilo.nome}
          {dia.descanso?.da_semana
            ? ': folga da semana'
            : dia.descanso?.automatico
              ? ' depois de um ciclo seguido'
              : ''}
        </p>
      )}

      {dia.treinos.map((t) => (
        <div key={t.id} className="mt-4 rounded-xl border border-border bg-surface-2 p-3">
          <div className="flex items-start justify-between gap-2">
            <p className="font-semibold">{t.treino ?? (dia.treinos.some((o) => o.treino) ? 'Exercícios avulsos' : 'Treino livre')}</p>
            <Link
              to={`/treino/editar/${t.id}`}
              className="flex shrink-0 items-center gap-1 rounded-lg border border-border px-2.5 py-1 text-sm font-semibold"
              aria-label={`Editar ${t.treino ?? 'treino livre'}`}
            >
              <Pencil aria-hidden="true" className="size-3.5" />
              Editar
            </Link>
          </div>
          <p className="text-sm text-text-muted">
            {[
              `${t.exercicios.length} ${t.exercicios.length === 1 ? 'exercício' : 'exercícios'}`,
              `${t.series} ${t.series === 1 ? 'série' : 'séries'}`,
              t.minutos !== null ? `${t.minutos} min` : null,
              t.importado ? 'importado' : null,
            ]
              .filter(Boolean)
              .join(' · ')}
          </p>
          {t.exercicios.length > 0 && (
            <ul className="mt-2 flex flex-col gap-1 text-sm">
              {t.exercicios.map((e, i) => (
                <li key={i} className="truncate">
                  {e}
                </li>
              ))}
            </ul>
          )}
          {t.pulados && (
            <ul className="mt-2 flex flex-col gap-1 border-t border-border pt-2 text-sm text-text-muted" aria-label="Exercícios que ficaram de fora">
              {t.pulados.map((p, i) => (
                <li key={i}>
                  {p.motivo ? 'Pulou' : 'Não fez'} <span className="text-text">{p.exercicio}</span>
                  {p.motivo && `: ${p.motivo}`}
                </li>
              ))}
            </ul>
          )}
          {t.observacoes && (
            <ul className="mt-2 flex flex-col gap-1 border-t border-border pt-2 text-sm" aria-label="Suas observações">
              {t.observacoes.map((o, i) => (
                <li key={i} className="flex items-start gap-2">
                  <StickyNote aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
                  <span className="min-w-0 break-words whitespace-pre-line">
                    <span className="text-text-muted">{o.exercicio}:</span> {o.texto}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </div>
      ))}

      {dia.cardio.length > 0 && <ListaCardio dia={dia} aoMudar={aoMudar} />}

      {(dia.marcadas ?? []).map((m) => (
        <p key={m.id} className="mt-4 flex items-center gap-2 rounded-xl border border-dashed border-border p-3 text-sm">
          <Activity aria-hidden="true" className="size-4 shrink-0 text-riqueza" />
          <span>
            <span className="font-semibold">{m.nome}</span> marcado, {duracao(m.minutos)}
          </span>
        </p>
      ))}

      {dia.previsto && (
        <div className="mt-4 rounded-xl border border-dashed border-[color-mix(in_srgb,var(--color-xp)_55%,transparent)] p-3">
          <p className="text-sm text-text-muted">{dia.estado === 'descanso' || dia.estado === 'atividade' ? 'Se quiser treinar assim mesmo' : 'Treino previsto'}</p>
          <p className="font-semibold text-xp">{dia.previsto}</p>
          {dia.hoje ? (
            <Link to="/" className={`${botao} mt-3`}>
              <Dumbbell aria-hidden="true" className="size-4" />
              Ver o treino de hoje
            </Link>
          ) : (
            <p className="mt-1 text-xs text-text-muted">
              Segue a recomendação do dia: se você faltar ou descansar antes, a previsão anda junto.
            </p>
          )}
        </div>
      )}

      {dia.descanso?.da_semana && (
        <p className="mt-1 text-sm text-text-muted">Sete dias menos a sua meta de treinos são folga. Falta é só o que passa disso.</p>
      )}

      {semTreinoRegistrado && (
        <Link to={`/treino/registrar?data=${dia.data}`} className={`${botaoSecundario} mt-4`}>
          <NotebookPen aria-hidden="true" className="size-4" />
          Treinei nesse dia: registrar
        </Link>
      )}
      {passouOuHoje && (
        // Exercício de força fora do treino (abdominal, flexão): séries e repetições, sem mexer
        // no treino do dia. O que é medido em tempo vai no formulário de atividade, abaixo.
        <Link to={`/treino/registrar?data=${dia.data}&avulso=1`} className={`${botaoSecundario} ${semTreinoRegistrado ? 'mt-2' : 'mt-4'}`}>
          <Plus aria-hidden="true" className="size-4" />
          Exercícios avulsos (ex.: abdominal)
        </Link>
      )}
      {dia.estado === 'vazio' && !dia.previsto && (
        <p className="mt-3 flex items-center gap-2 text-sm text-text-muted">
          <CalendarDays aria-hidden="true" className="size-4" />
          Nada registrado nem previsto para este dia.
        </p>
      )}

      {passouOuHoje && <FormCardio dia={dia} aoMudar={aoMudar} />}
      {podeDescansar && (!dia.descanso?.automatico || dia.descanso.da_semana) && <ControleDescanso dia={dia} aoMudar={aoMudar} />}
    </Cartao>
  )
}

function ControleDescanso({ dia, aoMudar }: { dia: DiaDaAgenda; aoMudar: () => void }) {
  const [motivo, setMotivo] = useState(dia.descanso?.motivo ?? '')
  const [enviando, setEnviando] = useState(false)
  const [erro, setErro] = useState('')

  async function agir(acao: () => Promise<void>) {
    setEnviando(true)
    setErro('')
    try {
      await acao()
      aoMudar()
    } catch (e) {
      setErro(mensagemDeErro(e))
    } finally {
      setEnviando(false)
    }
  }

  function marcar(ev: FormEvent) {
    ev.preventDefault()
    void agir(() => apiAgenda.marcarDescanso(dia.data, motivo))
  }

  if (dia.descanso?.marcado) {
    return (
      <div className="mt-4 border-t border-border pt-4">
        <button type="button" disabled={enviando} onClick={() => void agir(() => apiAgenda.desmarcarDescanso(dia.data))} className={`${botaoSecundario} w-full`}>
          <X aria-hidden="true" className="size-4" />
          Tirar o descanso
        </button>
        {erro && (
          <p role="alert" className="mt-2 text-sm text-forca">
            {erro}
          </p>
        )}
      </div>
    )
  }

  return (
    <form onSubmit={marcar} className="mt-4 flex flex-col gap-2 border-t border-border pt-4">
      <label htmlFor="motivo-descanso" className="text-sm font-semibold">
        Marcar como descanso
      </label>
      <input
        id="motivo-descanso"
        className={campo}
        value={motivo}
        maxLength={80}
        placeholder="Motivo (opcional): feriado, viagem…"
        onChange={(e) => setMotivo(e.target.value)}
      />
      <button type="submit" disabled={enviando} className={`${botaoSecundario} w-full`}>
        <Moon aria-hidden="true" className="size-4" />
        Marcar descanso
      </button>
      {erro && (
        <p role="alert" className="text-sm text-forca">
          {erro}
        </p>
      )}
    </form>
  )
}

// useAcao roda uma chamada à API com "enviando" e erro, e recarrega a agenda no fim.
function useAcao(aoMudar: () => void) {
  const [enviando, setEnviando] = useState(false)
  const [erro, setErro] = useState('')
  async function agir(acao: () => Promise<unknown>): Promise<boolean> {
    setEnviando(true)
    setErro('')
    try {
      await acao()
      aoMudar()
      return true
    } catch (e) {
      setErro(mensagemDeErro(e))
      return false
    } finally {
      setEnviando(false)
    }
  }
  return { enviando, erro, agir }
}

function ListaCardio({ dia, aoMudar }: { dia: DiaDaAgenda; aoMudar: () => void }) {
  const { enviando, erro, agir } = useAcao(aoMudar)
  return (
    <ul className="mt-4 flex flex-col gap-2" aria-label="Atividades do dia">
      {dia.cardio.map((c) => (
        <li key={c.id} className="flex items-center gap-3 rounded-xl border border-[color-mix(in_srgb,var(--color-riqueza)_40%,transparent)] bg-surface-2 p-3">
          <IconeAtividade tipo={c.tipo} className="size-5 shrink-0 text-riqueza" />
          <div className="min-w-0 flex-1">
            <p className="font-semibold break-words">{nomeDoCardio(c)}</p>
            <p className="text-sm text-text-muted">{detalheDoCardio(c)}</p>
          </div>
          <SegurarParaConfirmar
            rotulo={`Apagar ${nomeDoCardio(c)} de ${duracao(c.minutos)}`}
            disabled={enviando}
            aoConfirmar={() => void agir(() => apiAgenda.apagarCardio(c.id))}
            className="flex size-9 shrink-0 items-center justify-center rounded-lg border border-border text-text-muted"
          >
            <Trash2 aria-hidden="true" className="size-4" />
          </SegurarParaConfirmar>
        </li>
      ))}
      {erro && (
        <li role="alert" className="text-sm text-forca">
          {erro}
        </li>
      )}
    </ul>
  )
}

function FormCardio({ dia, aoMudar }: { dia: DiaDaAgenda; aoMudar: () => void }) {
  const [tipo, setTipo] = useState<TipoDeCardio>('bicicleta')
  const [descricao, setDescricao] = useState('')
  const [esforco, setEsforco] = useState<Esforco | null>(null)
  const [minutos, setMinutos] = useState('')
  const [ganho, setGanho] = useState<number | null>(null)
  const { enviando, erro, agir } = useAcao(aoMudar)
  const valor = Number(minutos)
  const livre = tipo === 'outro'
  const valido = Number.isInteger(valor) && valor >= 1 && valor <= 1440 && (!livre || descricao.trim() !== '')

  async function registrar(ev: FormEvent) {
    ev.preventDefault()
    if (!valido) return
    let xp = 0
    const ok = await agir(async () => {
      const c = await apiAgenda.registrarCardio(dia.data, tipo, valor, esforco, livre ? descricao : undefined)
      xp = (c?.creditos ?? []).reduce((soma, cr) => soma + cr.xp, 0)
    })
    if (ok) {
      setGanho(xp)
      setMinutos('')
      setDescricao('')
      setEsforco(null)
    }
  }

  // Aqui é o que se mede em tempo; exercício com séries vai em "Exercícios avulsos".
  const titulo = dia.cardio.length > 0 ? 'Registrar mais uma atividade' : 'Cardio ou outra atividade por tempo'

  return (
    <form onSubmit={(ev) => void registrar(ev)} className="mt-4 flex flex-col gap-2 border-t border-border pt-4">
      <p className="text-sm font-semibold">{titulo}</p>
      <div className="grid grid-cols-[minmax(0,1fr)_6.5rem] gap-2">
        <label className="sr-only" htmlFor="tipo-cardio">
          Tipo de atividade
        </label>
        <select id="tipo-cardio" className={campo} value={tipo} onChange={(e) => setTipo(e.target.value as TipoDeCardio)}>
          {TIPOS_DE_CARDIO.map((t) => (
            <option key={t.tipo} value={t.tipo}>
              {t.nome}
            </option>
          ))}
        </select>
        <label className="sr-only" htmlFor="minutos-cardio">
          Duração em minutos
        </label>
        <div className="relative">
          <input
            id="minutos-cardio"
            className={`${campo} w-full pr-10`}
            inputMode="numeric"
            placeholder="60"
            value={minutos}
            onChange={(e) => setMinutos(e.target.value.replace(/\D/g, '').slice(0, 4))}
          />
          <span aria-hidden="true" className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-sm text-text-muted">
            min
          </span>
        </div>
      </div>
      {livre && (
        <>
          <label className="sr-only" htmlFor="descricao-atividade">
            O que você fez
          </label>
          <input
            id="descricao-atividade"
            className={`${campo} w-full`}
            placeholder="O que você fez? Ex.: alongamento, yoga"
            maxLength={200}
            autoFocus
            value={descricao}
            onChange={(e) => setDescricao(e.target.value)}
          />
        </>
      )}
      <EscolherEsforco valor={esforco} aoMudar={setEsforco} />
      <button type="submit" disabled={enviando || !valido} className={`${botaoSecundario} w-full`}>
        <IconeAtividade tipo={tipo} className="size-4" />
        Registrar atividade
      </button>
      {ganho !== null && !erro && (
        <p role="status" className="text-sm text-text-muted">
          {ganho > 0 ? (
            <>
              Registrada · <span className="font-semibold text-xp">+{ganho} XP</span>
            </>
          ) : (
            'Registrada · o XP de atividade é um por dia'
          )}
        </p>
      )}
      {erro && (
        <p role="alert" className="text-sm text-forca">
          {erro}
        </p>
      )}
    </form>
  )
}
