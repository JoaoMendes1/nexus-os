import type { Excesso, Exercicio } from '../academia/tipos'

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

export type TreinoComExercicios = { id: number; nome: string; sequencia: number; exercicios: ItemDoPlano[]; excessos?: Excesso[] }

export type Plano = {
  id: number
  nome: string
  ativo: boolean
  // Grupos musculares que a recomendação do treino do dia favorece.
  prioridades: string[]
  treinos: TreinoComExercicios[]
}

// Toda rota do plano devolve os planos e os grupos musculares dos exercícios do usuário.
export type RespostaPlanos = { planos: Plano[]; grupos: string[] }

// O que se edita num exercício do plano. A carga vai sempre no total, como no registro.
export type ValoresItem = Pick<ItemDoPlano, 'series' | 'reps_min' | 'reps_max' | 'carga_kg' | 'descanso_s' | 'sugerir_progressao' | 'notas'>
