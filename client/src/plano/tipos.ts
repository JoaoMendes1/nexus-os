import type { Exercicio } from '../academia/tipos'

export type ItemDoPlano = {
  id: number
  posicao: number
  exercicio: Exercicio
  series: number
  reps_min: number
  reps_max: number
  carga_kg: number | null
  descanso_s: number | null
  sugerir_progressao: boolean
  notas: string | null
}

export type TreinoComExercicios = { id: number; nome: string; sequencia: number; exercicios: ItemDoPlano[] }

export type Plano = { id: number; nome: string; ativo: boolean; treinos: TreinoComExercicios[] }

// O que se edita num exercício do plano. A carga vai sempre no total, como no registro.
export type ValoresItem = Pick<ItemDoPlano, 'series' | 'reps_min' | 'reps_max' | 'carga_kg' | 'descanso_s' | 'sugerir_progressao' | 'notas'>
