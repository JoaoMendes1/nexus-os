export type EstadoProvedoresIA = {
  groq: boolean
  openrouter: boolean
  gemini: boolean
  voz_disponivel: boolean
  embeddings: boolean
  fallback_local: boolean
}

export type DadosComando = {
  exercicio?: string
  treino?: string
  carga_kg?: number | null
  carga_por_lado_kg?: number | null
  reps?: number | null
  rir?: number | null
  aquecimento?: boolean
  tipo_cardio?: string
  minutos?: number
  dia?: string
  motivo?: string
  dias_meta?: number
  notas?: string
  busca?: string
  pergunta_faltante?: string
}

export type ComandoEstruturado = {
  acao: string
  resumo: string
  requer_confirmacao: boolean
  provedor: string
  transcricao: string
  dados: DadosComando
}

export type ResultadoMemoria = {
  origem: 'memoria_pessoal' | 'base_tecnica'
  tipo: string
  titulo: string
  texto: string
  data?: string
  exercicio_id?: number | null
  score: number
}

export type ResultadoExecucaoIA = {
  ok: boolean
  mensagem: string
  acao: string
  memorias?: ResultadoMemoria[]
  progresso?: unknown
}

export type RevisaoSemanalIA = {
  semana_inicio: string
  provedor: string
  em_cache: boolean
  destaque: string
  pontos_fortes: string[]
  ajustes: string[]
  proximo_passo: string
}

export type ReferenciaSugeridaIA = {
  instrucoes: string
  musculos_secundarios: string[]
  video_url?: string
  busca_youtube_url: string
  provedor: string
}
