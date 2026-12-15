import type { Exercicio, SerieAnterior } from './tipos'

// Números no jeito brasileiro: 37,5 kg.
const numero = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 2 })

export function formatarNumero(v: number): string {
  return numero.format(v)
}

// A carga é sempre o total em kg. Em aparelho com carga por lado, a tela mostra o lado e o
// total: "30 kg por lado (60 kg)".
export function formatarCarga(kg: number | null, ex: Pick<Exercicio, 'por_lado' | 'unidade_carga'>): string | null {
  if (kg === null) return ex.unidade_carga === 'peso_corporal' ? 'peso do corpo' : null
  if (ex.por_lado) return `${numero.format(kg / 2)} kg por lado (${numero.format(kg)} kg)`
  return `${numero.format(kg)} kg`
}

export function formatarReps(reps: number | null, ex: Pick<Exercicio, 'unidade_reps'>): string | null {
  if (reps === null) return null
  return ex.unidade_reps === 'segundos' ? `${reps} s` : `${reps} reps`
}

// Uma série numa linha: "40 kg × 10". O que não foi informado fica de fora, sem inventar.
export function resumirSerie(s: Pick<SerieAnterior, 'carga_kg' | 'reps'>, ex: Exercicio): string {
  const carga = s.carga_kg === null ? null : ex.por_lado ? `${numero.format(s.carga_kg / 2)}/lado` : `${numero.format(s.carga_kg)} kg`
  const reps = s.reps === null ? null : ex.unidade_reps === 'segundos' ? `${s.reps} s` : `${s.reps}`
  if (carga && reps) return `${carga} × ${reps}`
  return carga ?? (reps ? `× ${reps}` : '—')
}

// Lê "37,5" ou "37.5". Vazio é null (não informado); texto que não é número também, e a tela
// avisa antes de mandar.
export function lerNumero(texto: string): number | null {
  const limpo = texto.trim().replace(',', '.')
  if (limpo === '') return null
  const v = Number(limpo)
  return Number.isFinite(v) ? v : null
}

export function formatarTempo(segundos: number): string {
  const s = Math.max(0, Math.ceil(segundos))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}

export function formatarData(iso: string): string {
  return new Date(iso).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
}

export function formatarHora(iso: string): string {
  return new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
}
