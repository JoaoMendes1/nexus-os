import { api } from '../api/cliente'
import type { Analise, ItemDoProgresso, ProgressoDoExercicio } from './tipos'

export const progresso = {
  lista: () => api<{ exercicios: ItemDoProgresso[] }>('/api/academia/progresso').then((r) => r.exercicios),
  exercicio: (id: number) => api<ProgressoDoExercicio>(`/api/academia/progresso/${id}`),
  analise: () => api<Analise>('/api/academia/analise'),
}
