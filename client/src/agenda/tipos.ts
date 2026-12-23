// Espelho de internal/academia/agenda.go.

export type EstadoDoDia = 'feito' | 'atividade' | 'faltou' | 'descanso' | 'previsto' | 'vazio'

export type TipoDeCardio =
  | 'futebol'
  | 'futevolei'
  | 'volei'
  | 'volei_praia'
  | 'corrida'
  | 'corrida_praia'
  | 'bicicleta'
  | 'caminhada'
  | 'natacao'
  | 'basquete'
  | 'tenis'
  | 'beach_tennis'
  | 'luta'
  | 'eliptico'
  | 'remo'
  | 'outro'

export type Esforco = 'leve' | 'medio' | 'forte'

// Esporte marcado para um dia (data) ou para toda semana (1 = segunda, 7 = domingo).
export type EsporteMarcado = {
  id: number
  data: string | null
  dia_da_semana: number | null
  tipo: TipoDeCardio
  nome: string
  minutos: number
  esforco: Esforco | null
}

// Espelho de internal/academia/cardio.go.
export type Cardio = {
  id: number
  data: string // AAAA-MM-DD
  tipo: TipoDeCardio
  minutos: number
  notas: string | null
  esforco?: Esforco | null
  // Estimativa; null sem peso registrado.
  kcal?: number | null
  // Só na resposta do registro: XP que rendeu (a 1ª atividade do dia rende).
  creditos?: { atributo: string; xp: number; motivo: string }[]
}

export type TreinoDaAgenda = {
  id: number
  treino: string | null // null é treino livre
  importado: boolean
  minutos: number | null // null quando registrado depois
  exercicios: string[]
  series: number
  // motivo vazio: concluiu o treino sem fazer e sem dizer por quê.
  pulados?: { exercicio: string; motivo: string }[]
  observacoes?: { exercicio: string; texto: string }[]
}

export type Descanso = {
  motivo: string | null
  automatico: boolean
  marcado: boolean
  da_semana?: boolean // folga da semana: 7 dias menos a meta
}

export type DiaDaAgenda = {
  data: string // AAAA-MM-DD
  do_mes: boolean
  hoje: boolean
  estado: EstadoDoDia
  treinos: TreinoDaAgenda[]
  previsto: string | null
  descanso: Descanso | null
  cardio: Cardio[] // atividades do dia, em qualquer estado
  marcadas?: EsporteMarcado[] // de hoje em diante, ainda não registrados
}

export type Agenda = {
  mes: string // AAAA-MM
  hoje: string
  dias: DiaDaAgenda[]
  resumo: { feitos: number; atividades: number; faltas: number; descansos: number; previstos: number }
}
