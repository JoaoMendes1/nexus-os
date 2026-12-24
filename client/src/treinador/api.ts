import { api } from '../api/cliente'
import type { Esforco } from '../agenda/tipos'
import type { Dor, Nivel3, NovoEsporte, RespostaDaFalta, Treinador } from './tipos'

const base = '/api/academia'

export const treinador = {
  ver: () => api<Treinador>(`${base}/treinador`),
  responder: (resposta: RespostaDaFalta) =>
    api<Treinador>(`${base}/treinador/resposta`, { metodo: 'POST', corpo: resposta }),
  acordei: (sono: Nivel3, disposicao: Nivel3) => api<Treinador>(`${base}/checkin`, { metodo: 'PUT', corpo: { sono, disposicao } }),
  // 0 volta ao plano e à meta de sempre.
  adaptarSemana: (dias: number) => api<Treinador>(`${base}/semana`, { metodo: 'PUT', corpo: { dias } }),
  marcarEsporte: (e: NovoEsporte) => api<Treinador>(`${base}/atividades-marcadas`, { metodo: 'POST', corpo: e }),
  desmarcarEsporte: (id: number) => api<Treinador>(`${base}/atividades-marcadas/${id}`, { metodo: 'DELETE' }),
  // O esporte marcado para ontem aconteceu? Com esforço, vira atividade registrada.
  confirmarEsporte: (id: number, dia: string, fez: boolean, esforco?: Esforco) =>
    api<Treinador>(`${base}/atividades-marcadas/${id}/resposta`, { metodo: 'POST', corpo: { dia, fez, esforco: esforco ?? null } }),
  pausar: (dor: Dor) => api<Treinador>(`${base}/treinador/pausas`, { metodo: 'PUT', corpo: dor }),
  retomar: (grupo: string) => api<Treinador>(`${base}/treinador/retomar`, { metodo: 'POST', corpo: { grupo } }),
  folgar: (dia: string) => api<void>(`${base}/descansos/${dia}`, { metodo: 'PUT', corpo: { motivo: 'Folga' } }),
  desfazerFolga: (dia: string) => api<void>(`${base}/descansos/${dia}`, { metodo: 'DELETE' }),
}
