import type { Esforco, EsporteMarcado, TipoDeCardio } from '../agenda/tipos'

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
    // Treinos que a pessoa quis para esta semana; 0 segue a meta de sempre.
    escolhidos: number
    // Os treinos foram montados com os exercícios do plano, para caber nos dias.
    adaptada: boolean
    sugestao: { dias: number; porque: string } | null
    dias: DiaDaSemana[]
  }
  pausas: Pausa[]
  // O que o corpo pede. amanha só vem depois de treinar ou jogar hoje.
  hoje: Prontidao
  amanha: Prontidao | null
  checkin: { sono: Nivel3; disposicao: Nivel3 } | null
  marcadas: EsporteMarcado[]
  // Esportes marcados para ontem (dia) sem registro.
  confirmar: (EsporteMarcado & { dia: string })[]
  cuidado: string
}

// 1 é o pior, 3 o melhor.
export type Nivel3 = 1 | 2 | 3

export type Prontidao = { nivel: 'normal' | 'leve' | 'descansar'; titulo: string; porque: string }

export type Pausa = {
  grupo: string
  ate: string
  // A pausa acabou, e o grupo volta com menos séries até a data.
  voltando: boolean
  // Sinal de alerta: sem data de volta na tela.
  alerta: boolean
  conselho: string
}

export type TipoDeDor = 'dor' | 'dor_muscular' | 'lesao_leve' | 'lesao'
// grupo é um grupo do catálogo ou uma região (Joelho, Lombar...). Sem dias, vale o padrão do tipo.
export type Dor = { grupo: string; tipo: TipoDeDor; dias?: number; alerta?: boolean }

export type NovoEsporte = { tipo: TipoDeCardio; minutos: number; esforco: Esforco | null; data?: string; dia_da_semana?: number }

export type MotivoDaFalta = 'descanso' | 'sem_tempo' | 'cansaco' | 'dor' | 'compromisso' | 'sem_vontade'
export type RespostaDaFalta = { motivo: MotivoDaFalta } & Partial<Dor>
