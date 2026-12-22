// Resposta de /api/academia/treinador (ver internal/academia/treinador.go).

export type EstadoDoDia = 'feito' | 'faltou' | 'descanso' | 'atividade' | 'vazio' | 'treino' | 'livre'

export type DiaDaSemana = {
  data: string
  hoje: boolean
  estado: EstadoDoDia
  // O treino feito ou o previsto.
  treino: string | null
  feriado: string | null
  // Folga posta pelo usuário, que pode ser desfeita.
  marcado: boolean
}

export type Treinador = {
  titulo: string
  texto: string
  // Dias sem treino que ainda não têm motivo (AAAA-MM-DD).
  perguntar: string[]
  semana: {
    meta: number
    feitos: number
    folgas: number
    situacao: 'cumprida' | 'com_folga' | 'sem_folga' | 'nao_fecha'
    frase: string
    lembrete: string
    dias: DiaDaSemana[]
  }
  pausas: { grupo: string; ate: string }[]
}

export type MotivoDaFalta = 'descanso' | 'sem_tempo' | 'cansaco' | 'dor' | 'compromisso' | 'sem_vontade'
export type RespostaDaFalta = { motivo: MotivoDaFalta; grupo?: string; dias?: number }
