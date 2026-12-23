import { formatarData, formatarNumero } from '../academia/formato'
import { Cartao } from '../components/ui/Cartao'
import { formatarPct } from './evolucao'
import { GraficoProgresso } from './GraficoProgresso'
import type { EvolucaoGeral, ItemDoProgresso } from './tipos'

// "No geral, estou evoluindo?": a média de todos os exercícios num número e numa linha.
export function CartaoEvolucaoGeral({ geral, lista }: { geral: EvolucaoGeral; lista: ItemDoProgresso[] }) {
  if (geral.pontos.length < 2) {
    return (
      <Cartao titulo="Evolução geral">
        <p className="text-sm text-text-muted">Aparece quando você repetir algum exercício em outro dia.</p>
      </Cartao>
    )
  }
  const medidos = lista.filter((i): i is ItemDoProgresso & { evolucao_pct: number } => i.evolucao_pct !== null)
  const conta = (f: (pct: number) => boolean) => medidos.filter((i) => f(Math.round(i.evolucao_pct))).length
  const pct = Math.round(geral.pontos[geral.pontos.length - 1].pct)
  const maior = medidos.reduce((m, i) => (i.evolucao_pct > m.evolucao_pct ? i : m), medidos[0])
  const desde = formatarData(`${geral.pontos[0].data}T12:00:00`)

  return (
    <Cartao titulo="Evolução geral">
      <div className="grid items-center gap-4 lg:grid-cols-[minmax(0,20rem)_minmax(0,1fr)]">
        <div>
          <p className={`numero font-display text-5xl font-bold ${pct > 0 ? 'text-riqueza' : ''}`}>{formatarPct(pct)}</p>
          <p className="mt-1">
            {pct > 0 ? 'mais forte' : pct < 0 ? 'abaixo do começo' : 'no nível do começo'}, em média, desde {desde}
          </p>
          <ul className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-sm">
            <Contagem n={conta((p) => p > 0)} um="subiu" varios="subiram" cor="text-riqueza" />
            <Contagem n={conta((p) => p === 0)} um="igual" varios="iguais" />
            <Contagem n={conta((p) => p < 0)} um="caiu" varios="caíram" />
          </ul>
          {maior && Math.round(maior.evolucao_pct) > 0 && (
            <p className="mt-2 text-sm text-text-muted">
              Quem mais subiu: {maior.exercicio.nome} ({formatarPct(maior.evolucao_pct)})
            </p>
          )}
        </div>
        <GraficoProgresso
          altura={180}
          oQue="dias de treino"
          unidade="%"
          formatar={formatarPct}
          pontos={geral.pontos.map((p) => ({
            data: `${p.data}T12:00:00`,
            valor: p.pct,
            detalhe: `${formatarPct(p.pct)} em média`,
            recorde: false,
          }))}
        />
      </div>
      <p className="mt-3 text-xs text-text-muted">
        Junta peso e repetições de {formatarNumero(geral.exercicios)}{' '}
        {geral.exercicios === 1 ? 'exercício feito' : 'exercícios feitos'} em pelo menos dois treinos.
      </p>
    </Cartao>
  )
}

function Contagem({ n, um, varios, cor = '' }: { n: number; um: string; varios: string; cor?: string }) {
  if (n === 0) return null
  return (
    <li>
      <span className={`numero font-semibold ${cor}`}>{n}</span> {n === 1 ? um : varios}
    </li>
  )
}
