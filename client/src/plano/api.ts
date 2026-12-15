import { api } from '../api/cliente'
import type { Plano, ValoresItem } from './tipos'

// Toda rota devolve os planos inteiros: a tela troca o que tem pelo que chegou.
const base = '/api/academia'
const planos = (r: { planos: Plano[] }) => r.planos

export const plano = {
  listar: () => api<{ planos: Plano[] }>(`${base}/planos`).then(planos),
  ativar: (id: number) => api<{ planos: Plano[] }>(`${base}/planos/${id}/ativar`, { metodo: 'POST', corpo: {} }).then(planos),
  adicionar: (treino: number, exercicioId: number, v: ValoresItem) =>
    api<{ planos: Plano[] }>(`${base}/plano-treinos/${treino}/exercicios`, {
      metodo: 'POST',
      corpo: { exercicio_id: exercicioId, ...v },
    }).then(planos),
  editar: (item: number, v: ValoresItem) =>
    api<{ planos: Plano[] }>(`${base}/plano-exercicios/${item}`, { metodo: 'PUT', corpo: v }).then(planos),
  remover: (item: number) => api<{ planos: Plano[] }>(`${base}/plano-exercicios/${item}`, { metodo: 'DELETE' }).then(planos),
  mover: (item: number, direcao: 'cima' | 'baixo') =>
    api<{ planos: Plano[] }>(`${base}/plano-exercicios/${item}/mover`, { metodo: 'POST', corpo: { direcao } }).then(planos),
}
