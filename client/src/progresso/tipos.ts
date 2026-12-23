import type { Excesso, Exercicio, Recorde } from '../academia/tipos'

export type SerieFeita = { carga_kg: number | null; reps: number; rir?: number | null }

export type ItemDoProgresso = {
  exercicio: Exercicio
  treinos: number
  ultima_vez: string
  melhor: SerieFeita
  // A maior carga do primeiro treino: a diferença para a melhor é o quanto subiu.
  primeira_carga_kg: number | null
  // Reps no primeiro treino com a carga de `melhor`: a diferença é o ganho sem mudar o peso.
  reps_na_estreia: number
}

export type TreinoDoExercicio = {
  sessao_id: number
  data: string
  treino: string | null
  importado: boolean
  series: SerieFeita[]
  melhor: SerieFeita
  um_rm_estimado_kg?: number
  volume_kg?: number
  recorde: Recorde | null
}

export type MarcaAtual = { reps: number; carga_kg: number | null; data: string }

export type ProgressoDoExercicio = {
  exercicio: Exercicio
  treinos: TreinoDoExercicio[]
  recordes: MarcaAtual[]
}

export type ResumoDaSemana = {
  inicio: string
  treinos: number
  meta: number
  series_validas: number
  volume_kg: number
}

export type VolumeDoGrupo = {
  grupo: string
  series: number
  series_semana_anterior: number
  volume_kg: number
  previsto_no_plano: number
  prioridade: boolean
}

export type Plato = {
  exercicio_id: number
  exercicio: string
  metrica: '1rm_estimado' | 'reps'
  melhor: number
  ultima: number
  sessoes: number
  rir_medio: number | null
  sugestao: string
}

export type DiaDoMapa = {
  data: string
  treinos: number
  series: number
  cardio_min: number
  descanso: boolean
}

export type MapaAnual = {
  inicio: string
  fim: string
  dias: DiaDoMapa[]
}

export type Analise = {
  semana: ResumoDaSemana
  volume: VolumeDoGrupo[]
  // Músculos que passaram do ponto num dia ou na semana.
  excessos?: Excesso[]
  platos: Plato[]
  mapa: MapaAnual
}
