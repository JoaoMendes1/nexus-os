import { ArrowDown, ArrowUp, Check, Minus, Shield, Target } from 'lucide-react'
import { Link } from 'react-router'
import { Cartao } from '../components/ui/Cartao'
import type { Liga, Missao, SemanaXP } from './tipos'

// Liga pessoal, meta de dias e missões da semana (docs/GAMIFICACAO.md). Tudo compara você
// com você mesmo: não há outros jogadores.
export function CartaoSemana({ semana, liga }: { semana: SemanaXP; liga: Liga }) {
  const proxima = liga.divisoes[liga.indice + 1]
  const faltam = Math.max(semana.meta - semana.dias, 0)
  return (
    <Cartao titulo="Missões da semana">
      <div className="flex items-center gap-3 rounded-xl bg-surface-2 p-3">
        <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-xp text-bg">
          <Shield aria-hidden="true" className="size-5" />
        </span>
        <div className="min-w-0 flex-1">
          <p className="font-semibold">
            Liga {liga.divisao}
            <span className="font-normal text-text-muted">
              {' '}
              · {semana.dias} de {semana.meta} {semana.meta === 1 ? 'dia' : 'dias'} de treino
            </span>
          </p>
          <p className="text-sm text-text-muted">{fraseDaLiga(semana, proxima, faltam)}</p>
        </div>
        {semana.meta_cumprida && <span className="numero text-sm font-semibold whitespace-nowrap text-xp">+{semana.xp_meta}</span>}
      </div>
      <BarraDias dias={semana.dias} meta={semana.meta} />
      <ul className="mt-4 flex flex-col gap-3">
        {semana.missoes.map((m) => (
          <ItemMissao key={m.id} missao={m} />
        ))}
      </ul>
      {liga.historico.length > 0 && <Historico liga={liga} />}
      <Link to="/ajustes#meta" className="mt-3 flex items-center gap-1.5 text-sm font-semibold text-xp">
        <Target aria-hidden="true" className="size-4" />
        Mudar a meta de dias
      </Link>
    </Cartao>
  )
}

function fraseDaLiga(semana: SemanaXP, proxima: string | undefined, faltam: number): string {
  if (semana.meta_cumprida) {
    return proxima ? `Meta batida: no domingo você sobe para ${proxima}.` : 'Meta batida: você segue no topo.'
  }
  const destino = proxima ? `para subir para ${proxima}` : 'para seguir no topo'
  return `${faltam === 1 ? 'Falta 1 dia' : `Faltam ${faltam} dias`} ${destino}.`
}

// Um quadradinho por dia da meta: os feitos ficam preenchidos.
function BarraDias({ dias, meta }: { dias: number; meta: number }) {
  return (
    <div
      role="progressbar"
      aria-label="Dias de treino na semana"
      aria-valuemin={0}
      aria-valuemax={meta}
      aria-valuenow={Math.min(dias, meta)}
      className="mt-3 flex gap-1.5"
    >
      {Array.from({ length: meta }, (_, i) => (
        <span key={i} className={`h-2 flex-1 rounded-full ${i < dias ? 'bg-xp' : 'bg-surface-2'}`} />
      ))}
    </div>
  )
}

function ItemMissao({ missao }: { missao: Missao }) {
  const fracao = missao.meta > 0 ? missao.feito / missao.meta : 0
  return (
    <li className="flex items-start gap-3">
      <span
        aria-hidden="true"
        className={`mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-lg ${
          missao.cumprida ? 'bg-disciplina text-bg' : 'border border-border'
        }`}
      >
        {missao.cumprida && <Check className="size-4" />}
      </span>
      <div className="min-w-0 flex-1">
        <p className="flex items-baseline justify-between gap-2">
          <span className="font-semibold">
            {missao.titulo}
            {missao.cumprida && <span className="sr-only"> (cumprida)</span>}
          </span>
          <span className="numero text-sm font-semibold whitespace-nowrap text-xp">+{missao.xp}</span>
        </p>
        <p className="text-sm text-text-muted">{missao.descricao}</p>
        {!missao.cumprida && missao.meta > 0 && (
          <div className="mt-1.5 flex items-center gap-2">
            <div
              role="progressbar"
              aria-label={`Progresso: ${missao.titulo}`}
              aria-valuemin={0}
              aria-valuemax={missao.meta}
              aria-valuenow={missao.feito}
              className="h-1.5 flex-1 overflow-hidden rounded-full bg-surface-2"
            >
              <div className="h-full rounded-full bg-disciplina" style={{ width: `${fracao * 100}%` }} />
            </div>
            <span className="numero text-xs text-text-muted">
              {missao.feito} de {missao.meta}
            </span>
          </div>
        )}
      </div>
    </li>
  )
}

const ICONES = { subiu: ArrowUp, manteve: Minus, desceu: ArrowDown }
const ROTULOS = { subiu: 'subiu', manteve: 'ficou', desceu: 'desceu' }

// Últimas semanas fechadas, da mais antiga para a mais nova.
function Historico({ liga }: { liga: Liga }) {
  const semanas = [...liga.historico].slice(0, 6).reverse()
  return (
    <div className="mt-4 border-t border-border pt-3">
      <p className="mb-2 text-xs font-semibold tracking-wider text-text-muted uppercase">Semanas anteriores</p>
      <ol className="flex flex-wrap gap-1.5">
        {semanas.map((s) => {
          const Icone = ICONES[s.resultado]
          const inicio = new Date(s.inicio).toLocaleDateString('pt-BR', { day: 'numeric', month: 'numeric', timeZone: 'UTC' })
          return (
            <li
              key={s.inicio}
              title={`Semana de ${inicio}: ${s.dias} de ${s.meta} dias, ${ROTULOS[s.resultado]} (${s.divisao})`}
              className="flex items-center gap-1 rounded-lg bg-surface-2 px-2 py-1 text-xs"
            >
              <Icone aria-hidden="true" className={`size-3.5 ${s.resultado === 'subiu' ? 'text-riqueza' : s.resultado === 'desceu' ? 'text-forca' : 'text-text-muted'}`} />
              <span className="numero">
                {s.dias}/{s.meta}
              </span>
              <span className="sr-only">
                Semana de {inicio}: {ROTULOS[s.resultado]}, {s.divisao}
              </span>
            </li>
          )
        })}
      </ol>
    </div>
  )
}
