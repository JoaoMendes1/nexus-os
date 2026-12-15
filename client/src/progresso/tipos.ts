import type { Exercicio, Recorde } from '../academia/tipos'

export type SerieFeita = { carga_kg: number | null; reps: number; rir?: number | null }

export type ItemDoProgresso = {
  exercicio: Exercicio
  treinos: number
  ultima_vez: string
  melhor: SerieFeita
}

export type TreinoDoExercicio = {
  sessao_id: number
  data: string
  treino: string | null
  importado: boolean
  series: SerieFeita[]
  melhor: SerieFeita
  recorde: Recorde | null
}

export type MarcaAtual = { reps: number; carga_kg: number | null; data: string }

export type ProgressoDoExercicio = {
  exercicio: Exercicio
  treinos: TreinoDoExercicio[]
  recordes: MarcaAtual[]
}
