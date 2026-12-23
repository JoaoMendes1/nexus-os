import { api } from '../api/cliente'
import type { Analise, EvolucaoGeral, ItemDoProgresso, ProgressoDoExercicio } from './tipos'

export const progresso = {
  lista: () => api<{ exercicios: ItemDoProgresso[]; geral: EvolucaoGeral }>('/api/academia/progresso'),
  exercicio: (id: number) => api<ProgressoDoExercicio>(`/api/academia/progresso/${id}`),
  analise: () => api<Analise>('/api/academia/analise'),
}
