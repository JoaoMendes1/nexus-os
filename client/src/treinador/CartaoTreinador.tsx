import { BellRing, CalendarDays, CalendarHeart, Check, Coffee, HeartPulse, MessageCircle, Minus, X, type LucideIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { lerDia } from '../academia/formato'
import { mensagemDeErro } from '../auth/passkey'
import { avisosLigadosAqui, suporteAvisos } from '../avisos/push'
import { Cartao } from '../components/ui/Cartao'
import { treinador as api } from './api'
import { chip, ComoEstou, EscolherDor } from './ComoEstou'
import { TreinosDaSemana } from './TreinosDaSemana'
import type { DiaDaSemana, MotivoDaFalta, Treinador } from './tipos'

const MOTIVOS: { valor: MotivoDaFalta; rotulo: string }[] = [
  { valor: 'descanso', rotulo: 'Foi descanso' },
  { valor: 'sem_tempo', rotulo: 'Sem tempo' },
  { valor: 'cansaco', rotulo: 'Cansaço ou doença' },
  { valor: 'dor', rotulo: 'Dor' },
  { valor: 'compromisso', rotulo: 'Viagem ou compromisso' },
  { valor: 'sem_vontade', rotulo: 'Faltou vontade' },
]

// O treinador: o que ele tem a dizer agora, a pergunta sobre as faltas e a semana até a meta.
// `aoMudar` avisa a tela que o treino do dia pode ter mudado (folga, dor).
export function CartaoTreinador({
  dados,
  aoAtualizar,
  aoMudar,
}: {
  dados: Treinador
  aoAtualizar: (t: Treinador) => void
  aoMudar: () => void
}) {
  const [ocupado, setOcupado] = useState(false)
  const [erro, setErro] = useState('')
  const [comDor, setComDor] = useState(false)

  async function executar(acao: () => Promise<Treinador>): Promise<boolean> {
    setOcupado(true)
    setErro('')
    try {
      aoAtualizar(await acao())
      setComDor(false)
      aoMudar()
      return true
    } catch (e) {
      setErro(mensagemDeErro(e))
      return false
    } finally {
      setOcupado(false)
    }
  }

  const hojeNaSemana = dados.semana.dias.find((d) => d.hoje)
  const alternarFolga = (d: DiaDaSemana) =>
    executar(async () => {
      await (d.marcado ? api.desfazerFolga(d.data) : api.folgar(d.data))
      return api.ver()
    })

  return (
    <Cartao titulo="Seu treinador">
      <div className="flex items-start gap-3">
        <span aria-hidden="true" className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-surface-2">
          <MessageCircle className="size-5 text-xp" />
        </span>
        <div className="min-w-0 flex-1" aria-live="polite">
          <p className="font-display text-xl leading-tight font-bold tracking-wide">{dados.titulo}</p>
          <p className="mt-1 text-text-muted">{dados.texto}</p>
        </div>
      </div>

      {/* O título às vezes fala de outra coisa (falta, meta batida): o recado do corpo não some. */}
      {dados.hoje.porque && !dados.texto.includes(dados.hoje.porque) && !dados.amanha && (
        <p className="mt-3 rounded-xl bg-surface-2 px-3 py-2.5 text-sm">
          <span className="font-semibold">{dados.hoje.titulo}.</span> {dados.hoje.porque}
        </p>
      )}
      {dados.cuidado && (
        <p className="mt-3 rounded-xl border border-forca px-3 py-2.5 text-sm">{dados.cuidado}</p>
      )}

      {dados.confirmar.map((c) => (
        <div key={c.id} role="group" aria-label={`${c.nome} de ontem`} className="mt-4 rounded-xl border border-border p-3">
          <p className="font-semibold">Teve {c.nome.toLowerCase()} ontem?</p>
          <div className="mt-2 flex flex-wrap gap-2">
            {(['leve', 'medio', 'forte'] as const).map((e) => (
              <button key={e} type="button" className={chip} disabled={ocupado} onClick={() => void executar(() => api.confirmarEsporte(c.id, c.dia, true, e))}>
                Sim, {e === 'medio' ? 'médio' : e}
              </button>
            ))}
            <button type="button" className={chip} disabled={ocupado} onClick={() => void executar(() => api.confirmarEsporte(c.id, c.dia, false))}>
              Não teve
            </button>
          </div>
        </div>
      ))}

      {dados.perguntar.length > 0 &&
        (comDor ? (
          <div className="mt-4">
            <EscolherDor ocupado={ocupado} aoVoltar={() => setComDor(false)} aoEscolher={(d) => void executar(() => api.responder({ motivo: 'dor', ...d }))} />
          </div>
        ) : (
          <div role="group" aria-label="Por que você não treinou?" className="mt-4 flex flex-wrap gap-2">
            {MOTIVOS.map((m) => (
              <button
                key={m.valor}
                type="button"
                className={chip}
                disabled={ocupado}
                onClick={() => (m.valor === 'dor' ? setComDor(true) : void executar(() => api.responder({ motivo: m.valor })))}
              >
                {m.rotulo}
              </button>
            ))}
          </div>
        ))}

      {dados.pausas.map((p) => (
        <div key={p.grupo} className="mt-4 rounded-xl bg-surface-2 px-3 py-2.5 text-sm">
          <p className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <HeartPulse aria-hidden="true" className="size-4 shrink-0 text-forca" />
            <span className="flex-1">
              <span className="font-semibold">{p.grupo}</span> {p.voltando ? 'voltando aos poucos' : 'em pausa'}
              {!p.alerta && ` até ${lerDia(p.ate).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })}`}
            </span>
            <button type="button" className="py-1 font-semibold text-xp" disabled={ocupado} onClick={() => void executar(() => api.retomar(p.grupo))}>
              {p.alerta ? 'Já tive avaliação' : p.voltando ? 'Voltei ao normal' : 'Já passou'}
            </button>
          </p>
          {p.conselho && <p className="mt-1 text-text-muted">{p.conselho}</p>}
        </div>
      ))}

      {hojeNaSemana && dados.hoje.nivel === 'descansar' && (hojeNaSemana.estado === 'treino' || hojeNaSemana.estado === 'livre') && (
        <button type="button" className={`${chip} mt-3 inline-flex items-center gap-2`} disabled={ocupado} onClick={() => void alternarFolga(hojeNaSemana)}>
          <Coffee aria-hidden="true" className="size-4" />
          Folgar hoje
        </button>
      )}

      <ComoEstou dados={dados} ocupado={ocupado} executar={executar} />

      <div className="mt-5 border-t border-border pt-4">
        <p className="font-semibold">{dados.semana.frase}</p>
        {dados.semana.lembrete && <p className="mt-1 text-sm text-text-muted">{dados.semana.lembrete}</p>}
        <ol aria-label="Plano da semana" className="mt-3 grid grid-cols-7 gap-1 sm:gap-1.5">
          {dados.semana.dias.map((d) => (
            <li key={d.data}>
              <Dia dia={d} ocupado={ocupado} aoTocar={() => void alternarFolga(d)} />
            </li>
          ))}
        </ol>
        <TreinosDaSemana semana={dados.semana} ocupado={ocupado} aoEscolher={(dias) => executar(() => api.adaptarSemana(dias))} />
        <p className="mt-2 text-sm text-text-muted">Não vai poder num desses dias? Toque nele para folgar.</p>
      </div>

      {erro && (
        <p role="alert" className="mt-3 rounded-xl border border-forca px-3 py-2 text-sm">
          {erro}
        </p>
      )}

      <div className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-sm font-semibold text-xp">
        <Link to="/agenda" className="flex items-center gap-1.5 py-1">
          <CalendarDays aria-hidden="true" className="size-4" />
          Ver a agenda do mês
        </Link>
        <ConviteAvisos />
      </div>
    </Cartao>
  )
}

const APARENCIA: Record<DiaDaSemana['estado'], { Icone: LucideIcon | null; classe: string; texto: string }> = {
  feito: { Icone: Check, classe: 'bg-forca text-bg', texto: 'treino feito' },
  faltou: { Icone: X, classe: 'bg-surface-2 text-text-muted', texto: 'sem treino' },
  descanso: { Icone: Coffee, classe: 'bg-surface-2 text-disciplina', texto: 'folga' },
  atividade: { Icone: HeartPulse, classe: 'bg-surface-2 text-riqueza', texto: 'cardio' },
  vazio: { Icone: Minus, classe: 'bg-surface-2 text-text-muted', texto: 'nada previsto' },
  treino: { Icone: null, classe: 'border border-xp text-xp', texto: 'treino previsto' },
  livre: { Icone: Coffee, classe: 'border border-dashed border-border text-text-muted', texto: 'pode folgar' },
}

function Dia({ dia, ocupado, aoTocar }: { dia: DiaDaSemana; ocupado: boolean; aoTocar: () => void }) {
  const { Icone, classe, texto } = APARENCIA[dia.estado]
  const data = lerDia(dia.data)
  const curto = data.toLocaleDateString('pt-BR', { weekday: 'short' }).replace('.', '')
  const longo = data.toLocaleDateString('pt-BR', { weekday: 'long' })
  const podeMudar = dia.estado === 'treino' || dia.estado === 'livre' || (dia.marcado && data >= inicioDeHoje())
  const rotulo = [longo, dia.feriado, texto, dia.treino].filter(Boolean).join(', ')

  const conteudo = (
    <>
      <span className={`text-xs first-letter:uppercase ${dia.hoje ? 'font-bold text-xp' : 'text-text-muted'}`}>{curto}</span>
      <span className={`flex h-11 w-full items-center justify-center rounded-xl ${classe} ${dia.hoje ? 'ring-2 ring-xp ring-offset-2 ring-offset-surface' : ''}`}>
        {Icone ? <Icone className="size-4" /> : <span className="numero text-sm font-semibold">{data.getDate()}</span>}
      </span>
      <span className="flex min-h-8 flex-col text-center text-[0.6875rem] leading-tight text-text-muted">
        {dia.treino}
        {dia.feriado && <CalendarHeart className="mx-auto mt-0.5 size-3.5 text-aventura" />}
      </span>
    </>
  )
  const classeDia = 'flex w-full flex-col items-center gap-1.5'
  if (!podeMudar) {
    return (
      <div className={classeDia}>
        <span className="sr-only">{rotulo}</span>
        <span aria-hidden="true" className="contents">
          {conteudo}
        </span>
      </div>
    )
  }
  return (
    <button
      type="button"
      className={classeDia}
      disabled={ocupado}
      aria-label={`${rotulo}. ${dia.marcado ? 'Desfazer a folga' : 'Folgar nesse dia'}`}
      onClick={aoTocar}
    >
      {conteudo}
    </button>
  )
}

function inicioDeHoje(): Date {
  const d = new Date()
  return new Date(d.getFullYear(), d.getMonth(), d.getDate())
}

// Só convida quem pode ligar os avisos e ainda não ligou neste aparelho.
function ConviteAvisos() {
  const [convidar, setConvidar] = useState(false)
  useEffect(() => {
    if (suporteAvisos() !== 'ok') return
    avisosLigadosAqui()
      .then((ligado) => setConvidar(!ligado))
      .catch(() => undefined)
  }, [])
  if (!convidar) return null
  return (
    <Link to="/ajustes#avisos" className="flex items-center gap-1.5 py-1">
      <BellRing aria-hidden="true" className="size-4" />
      Me avise no celular
    </Link>
  )
}
