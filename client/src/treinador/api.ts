import { api } from '../api/cliente'
import type { RespostaDaFalta, Treinador } from './tipos'

const base = '/api/academia'

export const treinador = {
  ver: () => api<Treinador>(`${base}/treinador`),
  responder: (resposta: RespostaDaFalta) =>
    api<Treinador>(`${base}/treinador/resposta`, { metodo: 'POST', corpo: resposta }),
  retomar: (grupo: string) => api<Treinador>(`${base}/treinador/retomar`, { metodo: 'POST', corpo: { grupo } }),
  folgar: (dia: string) => api<void>(`${base}/descansos/${dia}`, { metodo: 'PUT', corpo: { motivo: 'Folga' } }),
  desfazerFolga: (dia: string) => api<void>(`${base}/descansos/${dia}`, { metodo: 'DELETE' }),
}
