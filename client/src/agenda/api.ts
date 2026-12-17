import { api } from '../api/cliente'
import type { Agenda, Cardio, TipoDeCardio } from './tipos'

const base = '/api/academia'

export const agenda = {
  // mes "AAAA-MM"; sem ele, o mês atual.
  doMes: (mes?: string) => api<Agenda>(`${base}/agenda${mes ? `?mes=${mes}` : ''}`),
  marcarDescanso: (dia: string, motivo: string) =>
    api<void>(`${base}/descansos/${dia}`, { metodo: 'PUT', corpo: { motivo: motivo.trim() || null } }),
  desmarcarDescanso: (dia: string) => api<void>(`${base}/descansos/${dia}`, { metodo: 'DELETE' }),
  // Em "outro", a descrição (o que a pessoa escreveu) vai nas notas e vira o nome da atividade.
  registrarCardio: (dia: string, tipo: TipoDeCardio, minutos: number, descricao?: string) =>
    api<Cardio>(`${base}/cardio`, { metodo: 'POST', corpo: { data: dia, tipo, minutos, notas: descricao?.trim() || null } }),
  apagarCardio: (id: number) => api<void>(`${base}/cardio/${id}`, { metodo: 'DELETE' }),
}

// Os tipos na ordem do formulário, com o nome da tela.
export const TIPOS_DE_CARDIO: { tipo: TipoDeCardio; nome: string }[] = [
  { tipo: 'bicicleta', nome: 'Bicicleta' },
  { tipo: 'corrida', nome: 'Corrida' },
  { tipo: 'caminhada', nome: 'Caminhada' },
  { tipo: 'natacao', nome: 'Natação' },
  { tipo: 'eliptico', nome: 'Elíptico' },
  { tipo: 'remo', nome: 'Remo' },
  { tipo: 'outro', nome: 'Outra (escrever)' },
]

// O nome que a tela mostra. Em "outro", é o que a pessoa escreveu ("Abdominal"); registro
// antigo sem descrição fica "Outra atividade".
export function nomeDoCardio(c: Pick<Cardio, 'tipo' | 'notas'>): string {
  if (c.tipo === 'outro') return c.notas ? c.notas.charAt(0).toUpperCase() + c.notas.slice(1) : 'Outra atividade'
  return TIPOS_DE_CARDIO.find((t) => t.tipo === c.tipo)?.nome ?? c.tipo
}

// O que vai embaixo do nome: duração e, fora de "outro" (onde as notas já são o nome), as notas.
export function detalheDoCardio(c: Cardio): string {
  return [duracao(c.minutos), c.tipo === 'outro' ? null : c.notas].filter(Boolean).join(' · ')
}

// 60 -> "1 h", 90 -> "1 h 30 min", 45 -> "45 min".
export function duracao(minutos: number): string {
  const h = Math.floor(minutos / 60)
  const m = minutos % 60
  if (h === 0) return `${m} min`
  return m === 0 ? `${h} h` : `${h} h ${m} min`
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
