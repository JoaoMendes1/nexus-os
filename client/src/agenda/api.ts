import { api } from '../api/cliente'
import type { Agenda } from './tipos'

const base = '/api/academia'

export const agenda = {
  // mes "AAAA-MM"; sem ele, o mês atual.
  doMes: (mes?: string) => api<Agenda>(`${base}/agenda${mes ? `?mes=${mes}` : ''}`),
  marcarDescanso: (dia: string, motivo: string) =>
    api<void>(`${base}/descansos/${dia}`, { metodo: 'PUT', corpo: { motivo: motivo.trim() || null } }),
  desmarcarDescanso: (dia: string) => api<void>(`${base}/descansos/${dia}`, { metodo: 'DELETE' }),
}

// Mês vizinho de "AAAA-MM", sem passar por Date (que mudaria com o fuso).
export function outroMes(mes: string, delta: number): string {
  const [ano, m] = mes.split('-').map(Number)
  const total = ano * 12 + (m - 1) + delta
  return `${Math.floor(total / 12)}-${String((total % 12) + 1).padStart(2, '0')}`
}

export function nomeDoMes(mes: string): string {
  const [ano, m] = mes.split('-').map(Number)
  const nome = new Date(ano, m - 1, 1).toLocaleDateString('pt-BR', { month: 'long' })
  return `${nome.charAt(0).toUpperCase()}${nome.slice(1)} de ${ano}`
}
