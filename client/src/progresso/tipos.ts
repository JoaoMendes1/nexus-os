import type { Excesso, Exercicio, Recorde } from '../academia/tipos'

export type SerieFeita = { carga_kg: number | null; reps: number; rir?: number | null }

export type ItemDoProgresso = {
  exercicio: Exercicio
  treinos: number
  ultima_vez: string
  melhor: SerieFeita
  // A maior carga do primeiro treino: a diferença para a melhor é o quanto subiu.
  primeira_carga_kg: number | null
  // Do primeiro ao último treino medido, juntando peso e reps; null com menos de dois.
  evolucao_pct: number | null
}

export type EvolucaoGeral = {
  // Quantos exercícios entram na média.
  exercicios: number
  pontos: { data: string; pct: number }[]
}

export type TreinoDoExercicio = {
  sessao_id: number
  data: string
  treino: string | null
  importado: boolean
  series: SerieFeita[]
  melhor: SerieFeita
  // A melhor série do treino e o quanto ela está acima do primeiro; null se não dá para medir.
  evolucao: { pct: number; serie: SerieFeita } | null
  volume_kg?: number
  recorde: Recorde | null
}

export type MarcaAtual = { reps: number; carga_kg: number | null; data: string }

export type ProgressoDoExercicio = {
  exercicio: Exercicio
  treinos: TreinoDoExercicio[]
  recordes: MarcaAtual[]
}

export type ResumoDaSemana = {
  inicio: string
  treinos: number
  meta: number
  // Inclui as séries do treino aberto; `treinos` só conta os concluídos.
  series_validas: number
  volume_kg: number
  treino_aberto: boolean
}

export type VolumeDoGrupo = {
  grupo: string
  series: number
  series_semana_anterior: number
  volume_kg: number
  previsto_no_plano: number
  prioridade: boolean
}

export type Plato = {
  exercicio_id: number
  exercicio: string
  metrica: '1rm_estimado' | 'reps'
  melhor: number
  ultima: number
  sessoes: number
  rir_medio: number | null
  // O que falta para voltar a subir; a tela escolhe por ela para onde levar.
  causa: 'sem_sobra' | 'sobra_forca' | 'no_limite' | 'esforco_bom'
  sugestao: string
  // A melhor série do primeiro e do último dos treinos comparados.
  de: SerieFeita
  para: SerieFeita
  caiu: boolean
  // O último treino concluído com o exercício.
  sessao_id: number
  data: string
  // Está no treino aberto agora, com série por fazer.
  a_fazer: boolean
  no_plano: boolean
}

export type DiaDoMapa = {
  data: string
  treinos: number
  series: number
  cardio_min: number
  descanso: boolean
}

export type MapaAnual = {
  inicio: string
  fim: string
  dias: DiaDoMapa[]
}

export type Analise = {
  semana: ResumoDaSemana
  volume: VolumeDoGrupo[]
  // Músculos que passaram do ponto num dia ou na semana.
  excessos?: Excesso[]
  platos: Plato[]
  mapa: MapaAnual
}
