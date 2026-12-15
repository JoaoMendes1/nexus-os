import { api } from '../api/cliente'
import type { RespostaPlanos, ValoresItem } from './tipos'

// Toda rota devolve os planos inteiros (e os grupos): a tela troca o que tem pelo que chegou.
const base = '/api/academia'

export const plano = {
  listar: () => api<RespostaPlanos>(`${base}/planos`),
  ativar: (id: number) => api<RespostaPlanos>(`${base}/planos/${id}/ativar`, { metodo: 'POST', corpo: {} }),
  prioridades: (id: number, grupos: string[]) =>
    api<RespostaPlanos>(`${base}/planos/${id}/prioridades`, { metodo: 'PUT', corpo: { grupos } }),
  adicionar: (treino: number, exercicioId: number, v: ValoresItem) =>
    api<RespostaPlanos>(`${base}/plano-treinos/${treino}/exercicios`, {
      metodo: 'POST',
      corpo: { exercicio_id: exercicioId, ...v },
    }),
  editar: (item: number, v: ValoresItem) => api<RespostaPlanos>(`${base}/plano-exercicios/${item}`, { metodo: 'PUT', corpo: v }),
  remover: (item: number) => api<RespostaPlanos>(`${base}/plano-exercicios/${item}`, { metodo: 'DELETE' }),
  mover: (item: number, direcao: 'cima' | 'baixo') =>
    api<RespostaPlanos>(`${base}/plano-exercicios/${item}/mover`, { metodo: 'POST', corpo: { direcao } }),
}
