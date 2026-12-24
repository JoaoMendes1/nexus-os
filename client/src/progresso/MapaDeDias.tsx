import { useEffect, useMemo, useRef } from 'react'
import { lerDia } from '../academia/formato'
import { Cartao } from '../components/ui/Cartao'
import type { DiaDoMapa, MapaAnual } from './tipos'

const SEMANAS_MINIMAS = 8
const DIAS = ['seg', '', 'qua', '', 'sex', '', 'dom']

type Semana = { mes: string; dias: { data: string; info?: DiaDoMapa }[] }

function iso(d: Date): string {
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

// Começa na semana do primeiro registro: um ano quase todo vazio esconde os dias que importam.
function montarSemanas(mapa: MapaAnual): Semana[] {
  const porData = new Map(mapa.dias.map((d) => [d.data, d]))
  const todas: Semana[] = []
  const dia = lerDia(mapa.inicio)
  const fim = lerDia(mapa.fim)
  while (dia <= fim) {
    const semana: Semana = { mes: '', dias: [] }
    for (let i = 0; i < 7 && dia <= fim; i++, dia.setDate(dia.getDate() + 1)) {
      const data = iso(dia)
      semana.dias.push({ data, info: porData.get(data) })
    }
    todas.push(semana)
  }
  const primeira = todas.findIndex((s) => s.dias.some((d) => d.info))
  const semanas = todas.slice(Math.max(0, Math.min(primeira < 0 ? todas.length : primeira, todas.length - SEMANAS_MINIMAS)))
  let anterior = ''
  for (const s of semanas) {
    const mes = lerDia(s.dias[s.dias.length - 1].data).toLocaleDateString('pt-BR', { month: 'short' }).replace('.', '')
    if (mes !== anterior) s.mes = mes
    anterior = mes
  }
  return semanas
}

function oQueTeve(d?: DiaDoMapa): keyof typeof CORES {
  if (d && d.treinos > 0) return 'treino'
  if (d && d.cardio_min > 0) return 'cardio'
  return d?.descanso ? 'descanso' : 'nada'
}

const CORES = {
  treino: 'bg-xp',
  cardio: 'bg-disciplina',
  descanso: 'bg-[color-mix(in_srgb,var(--color-text-muted)_45%,transparent)]',
  nada: 'bg-surface-2',
}

export function MapaDeDias({ mapa }: { mapa: MapaAnual }) {
  const semanas = useMemo(() => montarSemanas(mapa), [mapa])
  const faixa = useRef<HTMLDivElement>(null)
  // O que interessa é o mais recente, na ponta direita.
  useEffect(() => {
    if (faixa.current) faixa.current.scrollLeft = faixa.current.scrollWidth
  }, [semanas])

  const treinados = mapa.dias.filter((d) => d.treinos > 0)
  const desde = treinados[0] && lerDia(treinados[0].data).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long' })
  const resumo = !desde ? 'Seu primeiro treino aparece aqui.' : `${treinados.length} ${treinados.length === 1 ? 'dia' : 'dias'} desde ${desde}`
  const legenda = (['treino', 'cardio', 'descanso'] as const).filter((t) => mapa.dias.some((d) => oQueTeve(d) === t))

  return (
    <Cartao className="space-y-3">
      <div>
        <h2 className="font-display text-lg font-bold">Dias que você treinou</h2>
        <p className="text-sm text-text-muted">{resumo}</p>
      </div>
      <div className="flex gap-2">
        <div aria-hidden="true" className="flex shrink-0 flex-col gap-1 pt-5 text-xs text-text-muted">
          {DIAS.map((d, i) => (
            <span key={i} className="flex h-4.5 items-center">
              {d}
            </span>
          ))}
        </div>
        <div ref={faixa} className="sem-barra overflow-x-auto">
          <div className="flex w-max gap-1" role="img" aria-label={resumo}>
            {semanas.map((s) => (
              <div key={s.dias[0].data} className="flex w-4.5 flex-col gap-1">
                <span className="h-4 text-xs whitespace-nowrap text-text-muted">{s.mes}</span>
                {s.dias.map((d) => (
                  <span key={d.data} className={`size-4.5 rounded-sm ${CORES[oQueTeve(d.info)]}`} />
                ))}
              </div>
            ))}
          </div>
        </div>
      </div>
      {legenda.length > 1 && (
        <p className="flex flex-wrap gap-4 text-xs text-text-muted">
          {legenda.map((t) => (
            <span key={t} className="flex items-center gap-1.5 capitalize">
              <span aria-hidden="true" className={`size-3 rounded-xs ${CORES[t]}`} />
              {t}
            </span>
          ))}
        </p>
      )}
    </Cartao>
  )
}
