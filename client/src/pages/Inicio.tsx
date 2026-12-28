import { CalendarCheck, CalendarDays, ClipboardList, NotebookPen, Sparkles, TrendingUp, type LucideIcon } from 'lucide-react'
import { useCallback, useContext, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { academia } from '../academia/api'
import { dataRelativa, lerDia } from '../academia/formato'
import { AvisoDoQueFaltou } from '../academia/OQueFaltou'
import { TreinoDoDia } from '../academia/TreinoDoDia'
import type { ComoComecar, Estado } from '../academia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { SessaoContext } from '../auth/sessao'
import { Esqueleto } from '../components/movimento/Esqueleto'
import { NumeroAnimado } from '../components/movimento/NumeroAnimado'
import { seguirCursor } from '../components/movimento/seguirCursor'
import { Cartao } from '../components/ui/Cartao'
import { useAppClaudeConectado } from '../mcp/conexaoClaude'
import { LinkClaude } from '../mcp/LinkClaude'
import { treinador as apiTreinador } from '../treinador/api'
import { CartaoTreinador } from '../treinador/CartaoTreinador'
import type { Treinador } from '../treinador/tipos'
import { BarraXP } from '../xp/BarraXP'
import { CartaoConquistas } from '../xp/CartaoConquistas'
import { CartaoSemana } from '../xp/CartaoSemana'
import { nomeDoMotivo, type ResumoXP } from '../xp/tipos'
import { useXP } from '../xp/useXP'

const DIAS = ['Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb', 'Dom']

export function Inicio() {
  const xp = useXP()
  const claudeConectado = useAppClaudeConectado()
  const [estado, setEstado] = useState<Estado | null>(null)
  const [ocupado, setOcupado] = useState(false)
  const [erro, setErro] = useState('')
  const navegar = useNavigate()

  const [treinador, setTreinador] = useState<Treinador | null | undefined>(undefined) // undefined: carregando

  const carregarEstado = useCallback(() => {
    academia
      .estado()
      .then(setEstado)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])
  useEffect(() => {
    carregarEstado()
    // Sem o treinador a tela continua útil: o treino do dia e a semana simples aparecem.
    apiTreinador
      .ver()
      .then(setTreinador)
      .catch(() => setTreinador(null))
  }, [carregarEstado])

  const comecar = useCallback(
    async (treinoId: number | null, como?: ComoComecar) => {
      setOcupado(true)
      setErro('')
      try {
        await academia.comecar(treinoId, como)
        void navegar('/treino')
      } catch (e) {
        setErro(mensagemDeErro(e))
        setOcupado(false)
      }
    },
    [navegar],
  )

  return (
    <div className="cascata flex flex-col gap-4">
      <h1 className="sr-only">Início</h1>
      <Personagem xp={xp} semana={estado?.semana.length ?? null} />
      {erro && (
        <p role="alert" className="rounded-xl border border-forca px-4 py-3 text-sm">
          {erro}
        </p>
      )}
      <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div className="cascata flex flex-col gap-4">
          {treinador === undefined && <Esqueleto linhas={3} />}
          {treinador && <CartaoTreinador dados={treinador} aoAtualizar={setTreinador} aoMudar={carregarEstado} />}
          {estado?.reposicao && <AvisoDoQueFaltou reposicao={estado.reposicao} />}
          {estado ? (
            <TreinoDoDia estado={estado} ocupado={ocupado} aoComecar={(id, como) => void comecar(id, como)} />
          ) : (
            !erro && <Esqueleto linhas={5} />
          )}
          {xp && <CartaoSemana semana={xp.semana} liga={xp.liga} />}
          {xp?.conquistas && xp.conquistas.length > 0 && <CartaoConquistas conquistas={xp.conquistas} />}
        </div>
        <div className="cascata flex flex-col gap-4 lg:sticky lg:top-6">
          <div className="grid grid-cols-2 gap-2 lg:grid-cols-1 lg:gap-3">
            <Atalho para="/progresso" Icone={TrendingUp} titulo="Meu progresso" texto="Recordes e evolução" />
            <Atalho para="/planos" Icone={ClipboardList} titulo="Meu plano" texto="Treinos e prioridades" />
            <Atalho para="/treino/registrar" Icone={NotebookPen} titulo="Registrar treino feito" texto="Tudo de uma vez" />
            <LinkClaude conectado={claudeConectado} className={classeAtalho} onPointerMove={seguirCursor}>
              <ConteudoAtalho Icone={Sparkles} titulo="Falar com o Claude" texto="Registrar por conversa" />
            </LinkClaude>
          </div>
          {estado && treinador === null && <Semana semana={estado.semana} />}
          {xp && xp.extrato.length > 0 && <Acontecimentos xp={xp} />}
        </div>
      </div>
    </div>
  )
}

function saudacao(agora = new Date()): string {
  const h = agora.getHours()
  return h < 12 ? 'Bom dia' : h < 18 ? 'Boa tarde' : 'Boa noite'
}

function Personagem({ xp, semana }: { xp: ResumoXP | null; semana: number | null }) {
  const sessao = useContext(SessaoContext)
  const nome = sessao.estado === 'dentro' ? sessao.usuario.nome.split(' ')[0] : ''
  const hoje = new Date().toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long' })
  return (
    <section aria-label="Personagem" className="flex flex-col gap-4 rounded-2xl border border-border bg-surface p-5 md:flex-row md:items-center">
      <div className="flex min-w-0 flex-1 items-center gap-4">
        <span
          aria-hidden="true"
          className="relative flex size-14 shrink-0 items-center justify-center rounded-2xl bg-linear-to-br from-xp to-forca font-display text-2xl font-bold text-bg"
        >
          {(nome || '?').charAt(0).toUpperCase()}
          {xp && (
            <span className="absolute -right-2 -bottom-2 rounded-md border border-xp bg-bg px-1.5 text-xs text-xp">Nv {xp.geral.nivel}</span>
          )}
        </span>
        <div className="min-w-0 flex-1">
          <p className="font-display text-xl font-bold tracking-wide">
            {saudacao()}
            {nome && `, ${nome}`}
          </p>
          <p className="text-sm text-text-muted first-letter:uppercase">{hoje}</p>
          {xp && (
            <p className="mt-1 flex flex-wrap items-center gap-2 text-sm">
              <span className="rounded-md bg-xp px-1.5 font-display font-bold text-bg">
                <span className="sr-only">Patente </span>
                {xp.patente.rank}
              </span>
              <span className="font-semibold">{xp.patente.titulo}</span>
              {xp.patente.proxima && (
                <span className="text-text-muted">
                  · {xp.patente.proxima.rank} no nível {xp.patente.proxima.nivel_minimo}
                </span>
              )}
            </p>
          )}
          {xp && (
            <div className="mt-2 flex max-w-xl items-center gap-3">
              <span className="flex-1">
                <BarraXP nivel={xp.geral} rotulo="XP para o próximo nível" />
              </span>
              <span className="text-sm whitespace-nowrap">
                <NumeroAnimado className="numero font-semibold text-xp" valor={xp.geral.xp_no_nivel} />
                <span className="text-text-muted"> de {xp.geral.xp_do_nivel} XP</span>
              </span>
            </div>
          )}
        </div>
      </div>
      <div className="grid grid-cols-3 gap-2 md:flex">
        <Numero valor={semana} rotulo={semana === 1 ? 'treino na semana' : 'treinos na semana'} />
        <Numero valor={xp ? xp.geral.nivel : null} rotulo="nível" destaque />
        <Numero valor={xp ? xp.geral.xp : null} rotulo="XP no total" />
      </div>
    </section>
  )
}

function Numero({ valor, rotulo, destaque = false }: { valor: number | null; rotulo: string; destaque?: boolean }) {
  const classe = `numero block font-display text-xl font-bold ${destaque ? 'text-xp' : ''}`
  return (
    <div className="rounded-xl border border-border bg-surface-2 px-3 py-2 text-center md:min-w-28">
      {valor === null ? <span className={classe}>—</span> : <NumeroAnimado className={classe} valor={valor} />}
      <span className="text-xs text-text-muted">{rotulo}</span>
    </div>
  )
}

const classeAtalho =
  'cartao-luz flex flex-col items-center gap-2 rounded-2xl border border-border bg-surface p-3 text-center text-sm font-semibold lg:flex-row lg:gap-3 lg:p-4 lg:text-left'

function Atalho({ para, Icone, titulo, texto }: { para: string; Icone: LucideIcon; titulo: string; texto: string }) {
  return (
    <Link to={para} className={classeAtalho} onPointerMove={seguirCursor}>
      <ConteudoAtalho Icone={Icone} titulo={titulo} texto={texto} />
    </Link>
  )
}

function ConteudoAtalho({ Icone, titulo, texto }: { Icone: LucideIcon; titulo: string; texto: string }) {
  return (
    <>
      <span className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-surface-2">
        <Icone aria-hidden="true" className="size-5 text-xp" />
      </span>
      <span>
        {titulo}
        <span className="hidden text-xs font-normal text-text-muted lg:block">{texto}</span>
      </span>
    </>
  )
}

// A semana em quadradinhos: treino feito, hoje e o que falta.
function Semana({ semana }: { semana: Estado['semana'] }) {
  const hoje = new Date()
  const indiceHoje = (hoje.getDay() + 6) % 7
  const feitos = new Map<number, string[]>()
  for (const t of semana) {
    const i = (lerDia(t.data).getDay() + 6) % 7
    feitos.set(i, [...(feitos.get(i) ?? []), t.treino ?? 'Treino livre'])
  }
  return (
    <Cartao titulo="Esta semana">
      <ol className="grid grid-cols-7 gap-1.5 text-center text-xs">
        {DIAS.map((d, i) => {
          const treinos = feitos.get(i)
          return (
            <li key={d} className="flex flex-col items-center gap-1.5 text-text-muted">
              <span
                title={treinos?.join(', ')}
                className={`flex size-9 items-center justify-center rounded-xl ${
                  treinos ? 'bg-forca text-bg' : 'bg-surface-2'
                } ${i === indiceHoje ? 'ring-2 ring-xp' : ''}`}
              >
                {treinos && <CalendarCheck aria-hidden="true" className="size-4" />}
              </span>
              <span className={i === indiceHoje ? 'font-semibold text-xp' : ''}>{d}</span>
              {treinos && <span className="sr-only">{treinos.join(', ')}</span>}
            </li>
          )
        })}
      </ol>
      <p className="mt-3 text-sm text-text-muted">
        {semana.length === 0
          ? 'Nenhum treino ainda nesta semana.'
          : semana
              .map((t) => `${t.treino ?? 'Treino livre'} (${dataRelativa(t.data)})`)
              .reverse()
              .join(' · ')}
      </p>
      <Link to="/agenda" className="mt-3 flex items-center gap-1.5 text-sm font-semibold text-xp">
        <CalendarDays aria-hidden="true" className="size-4" />
        Ver a agenda do mês
      </Link>
    </Cartao>
  )
}

function Acontecimentos({ xp }: { xp: ResumoXP }) {
  return (
    <Cartao titulo="O que aconteceu">
      <ul className="flex flex-col divide-y divide-border">
        {xp.extrato.slice(0, 5).map((l, i) => (
          <li key={i} className="flex items-start gap-3 py-2.5 text-sm">
            <span aria-hidden="true" className={`mt-1.5 size-2 shrink-0 rounded-full ${l.motivo === 'recorde_pessoal' ? 'bg-xp' : l.atributo === 'disciplina' ? 'bg-disciplina' : 'bg-forca'}`} />
            <span className="flex-1">
              <span className="block font-semibold">{nomeDoMotivo(l.motivo, l.detalhe)}</span>
              <span className="text-text-muted first-letter:uppercase">{dataRelativa(l.quando)}</span>
            </span>
            <span className="numero font-semibold text-xp">+{l.xp}</span>
          </li>
        ))}
      </ul>
    </Cartao>
  )
}
