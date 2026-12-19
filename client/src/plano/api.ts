import { api } from '../api/cliente'
import type { RespostaPlanos, ValoresItem } from './tipos'

// Toda rota devolve os planos inteiros (e os grupos): a tela troca o que tem pelo que chegou.
const base = '/api/academia'

export const plano = {
  listar: () => api<RespostaPlanos>(`${base}/planos`),
  criar: (nome: string, treinos: string[]) =>
    api<RespostaPlanos>(`${base}/planos`, { metodo: 'POST', corpo: { nome, treinos } }),
  renomear: (id: number, nome: string) =>
    api<RespostaPlanos>(`${base}/planos/${id}`, { metodo: 'PUT', corpo: { nome } }),
  apagar: (id: number) => api<RespostaPlanos>(`${base}/planos/${id}`, { metodo: 'DELETE' }),
  ativar: (id: number) => api<RespostaPlanos>(`${base}/planos/${id}/ativar`, { metodo: 'POST', corpo: {} }),
  prioridades: (id: number, grupos: string[]) =>
    api<RespostaPlanos>(`${base}/planos/${id}/prioridades`, { metodo: 'PUT', corpo: { grupos } }),
  adicionarTreino: (planoId: number, nome: string) =>
    api<RespostaPlanos>(`${base}/planos/${planoId}/treinos`, { metodo: 'POST', corpo: { nome } }),
  renomearTreino: (treinoId: number, nome: string) =>
    api<RespostaPlanos>(`${base}/plano-treinos/${treinoId}`, { metodo: 'PUT', corpo: { nome } }),
  apagarTreino: (treinoId: number) =>
    api<RespostaPlanos>(`${base}/plano-treinos/${treinoId}`, { metodo: 'DELETE' }),
  reordenar: (treinoId: number, ordem: number[]) =>
    api<RespostaPlanos>(`${base}/plano-treinos/${treinoId}/reordenar`, { metodo: 'POST', corpo: { ordem } }),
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
