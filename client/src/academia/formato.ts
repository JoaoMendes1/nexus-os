import type { Alvo, Exercicio, SerieAnterior } from './tipos'

// Textos da academia em linguagem de gente: "26 kg em cada halter", "3 séries de 8 a 10",
// nunca abreviações como "26/lado" ou "3 × 8–10". O número continua exato; só a forma muda.

const numero = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 2 })

export function formatarNumero(v: number): string {
  return numero.format(v)
}

type ComCarga = Pick<Exercicio, 'por_lado' | 'unidade_carga' | 'nome' | 'equipamento'>

// Halter é por lado por natureza: cada mão segura um. O nome ou o equipamento dizem.
export function ehHalter(ex: Pick<Exercicio, 'nome' | 'equipamento'>): boolean {
  return /halter/i.test(ex.nome) || /halter/i.test(ex.equipamento ?? '')
}

// Polia, halter e máquina de pino não levam anilha; sem pista no nome nem no equipamento, pode levar.
export function usaAnilhas(ex: Pick<Exercicio, 'nome' | 'equipamento'>): boolean {
  const texto = `${ex.nome} ${ex.equipamento ?? ''}`
  return /anilha/i.test(texto) || !/polia|cabo|corda|halter|m[áa]quina/i.test(texto)
}

// Onde vai a carga digitada: "em cada halter", "de cada lado" ou nada (aparelho, polia).
export function ondeVaiACarga(ex: ComCarga): string {
  if (!ex.por_lado) return ''
  return ehHalter(ex) ? 'em cada halter' : 'de cada lado'
}

// A carga guardada é sempre o total. Com halter, mostra a de cada mão (o total de dois
// halteres não ajuda ninguém); com barra ou aparelho por lado, o lado e o total.
export function formatarCarga(kg: number | null, ex: ComCarga): string | null {
  if (kg === null) return ex.unidade_carga === 'peso_corporal' ? 'peso do corpo' : null
  if (!ex.por_lado) return `${numero.format(kg)} kg`
  if (ehHalter(ex)) return `${numero.format(kg / 2)} kg em cada halter`
  return `${numero.format(kg / 2)} kg de cada lado (${numero.format(kg)} kg no total)`
}

// Carga no que se digita e se lê na academia: a de cada lado quando é por lado.
export function cargaNaMao(kg: number, ex: Pick<Exercicio, 'por_lado'>): number {
  return ex.por_lado ? kg / 2 : kg
}

export function formatarReps(reps: number | null, ex: Pick<Exercicio, 'unidade_reps'>): string | null {
  if (reps === null) return null
  if (ex.unidade_reps === 'segundos') return `${reps} segundos`
  return reps === 1 ? '1 repetição' : `${reps} repetições`
}

function faixa(min: number, max: number): string {
  return min === max ? `${min}` : `${min} a ${max}`
}

// A meta do plano: "3 séries de 8 a 10" (curta) ou "3 séries de 8 a 10 repetições" (longa).
// Em segundos: "3 vezes de 30 a 45 segundos".
export function formatarMeta(alvo: Pick<Alvo, 'series' | 'reps_min' | 'reps_max'>, ex: Pick<Exercicio, 'unidade_reps'>, longa = false): string {
  const series = alvo.series === 1 ? '1' : `${alvo.series}`
  const reps = faixa(alvo.reps_min, alvo.reps_max)
  if (ex.unidade_reps === 'segundos') return `${series} ${alvo.series === 1 ? 'vez' : 'vezes'} de ${reps} segundos`
  return `${series} ${alvo.series === 1 ? 'série' : 'séries'} de ${reps}${longa ? ' repetições' : ''}`
}

// Uma série curta, para listas: "26 kg × 8". A carga é a de cada lado quando é por lado; a
// tela diz uma vez, no título da lista, o que o número significa (ondeVaiACarga).
export function resumirSerie(s: Pick<SerieAnterior, 'carga_kg' | 'reps'>, ex: Exercicio): string {
  const carga = s.carga_kg === null ? null : `${numero.format(cargaNaMao(s.carga_kg, ex))} kg`
  const reps = s.reps === null ? null : ex.unidade_reps === 'segundos' ? `${s.reps} s` : `${s.reps}`
  if (carga && reps) return `${carga} × ${reps}`
  return carga ?? (reps ? (ex.unidade_reps === 'segundos' ? reps : `${reps} repetições`) : '—')
}

// Uma série por extenso: "26 kg em cada halter · 8 repetições".
export function descreverSerie(s: Pick<SerieAnterior, 'carga_kg' | 'reps'>, ex: Exercicio): string {
  return [formatarCarga(s.carga_kg, ex), formatarReps(s.reps, ex)].filter(Boolean).join(' · ') || '—'
}

export function formatarDescanso(segundos: number): string {
  const min = Math.floor(segundos / 60)
  const s = segundos % 60
  if (min === 0) return `${s} s`
  if (s === 0) return `${min} min`
  if (s === 30) return `${min} min e meio`
  return `${min} min e ${s} s`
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

function formatarDiaMes(d: Date): string {
  return d.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
}

// "45 min", "1h", "1h40".
export function formatarDuracao(minutos: number): string {
  if (minutos < 60) return `${minutos} min`
  const resto = minutos % 60
  return `${Math.floor(minutos / 60)}h${resto ? String(resto).padStart(2, '0') : ''}`
}

export function formatarHora(iso: string): string {
  return new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
}

function meiaNoite(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
}

// Data a partir de "AAAA-MM-DD" (dia local) ou de um instante ISO.
export function lerDia(texto: string): Date {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(texto)
  return m ? new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3])) : new Date(texto)
}

// "hoje", "ontem", "há 3 dias" até uma semana; depois, a data.
export function dataRelativa(texto: string, agora = new Date()): string {
  const dias = Math.round((meiaNoite(agora) - meiaNoite(lerDia(texto))) / 86_400_000)
  if (dias === 0) return 'hoje'
  if (dias === 1) return 'ontem'
  if (dias > 1 && dias < 7) return `há ${dias} dias`
  return lerDia(texto).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
}

// "hoje", "amanhã", "na quinta" ou, daqui a mais de uma semana, "em 08/01".
export function quando(data: string, agora = new Date()): string {
  const d = lerDia(data)
  const dias = Math.round((d.getTime() - new Date(agora.getFullYear(), agora.getMonth(), agora.getDate()).getTime()) / 86_400_000)
  if (dias === 0) return 'hoje'
  if (dias === 1) return 'amanhã'
  if (dias > 6) return `em ${formatarDiaMes(d)}` // "na quinta" seria lido como a desta semana
  const nome = d.toLocaleDateString('pt-BR', { weekday: 'long' }).replace('-feira', '')
  return `${nome === 'sábado' || nome === 'domingo' ? 'no' : 'na'} ${nome}`
}

// Título do treino pelo que ele trabalha: "Treino de pernas". Sem grupo, o nome do plano.
export function tituloDoTreino(grupos: string[], nome: string): string {
  return grupos[0] ? `Treino de ${grupos[0].toLowerCase()}` : nome
}

// Os grupos por extenso: "peito, ombros e tríceps".
export function listarGrupos(grupos: string[], limite = 3): string {
  const g = grupos.slice(0, limite).map((x) => x.toLowerCase())
  if (g.length <= 1) return g[0] ?? ''
  return `${g.slice(0, -1).join(', ')} e ${g.at(-1)}`
}

// Os grupos de uma lista de exercícios, do que aparece mais ao que aparece menos.
export function gruposDe(exercicios: Pick<Exercicio, 'grupo'>[]): string[] {
  const conta = new Map<string, number>()
  for (const e of exercicios) if (e.grupo) conta.set(e.grupo, (conta.get(e.grupo) ?? 0) + 1)
  return [...conta.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([g]) => g)
}

// Duração aproximada: cada série leva uns 45 s, mais o descanso do plano (ou 90 s).
export function duracaoEstimada(alvos: Pick<Alvo, 'series' | 'descanso_s'>[]): string {
  const s = alvos.reduce((t, a) => t + a.series * (45 + (a.descanso_s ?? 90)), 0)
  const min = Math.max(5, Math.round(s / 60 / 5) * 5)
  return `uns ${min} min`
}
