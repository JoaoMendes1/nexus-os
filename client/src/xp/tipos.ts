// Respostas de /api/xp (ver internal/xp).

export type Atributo = 'forca' | 'disciplina' | 'riqueza' | 'mente' | 'aventura'

export type Nivel = { nivel: number; xp: number; xp_no_nivel: number; xp_do_nivel: number }

export type FaixaPatente = { rank: string; titulo: string; nivel_minimo: number }

export type Patente = FaixaPatente & { proxima: FaixaPatente | null }

export type Missao = {
  id: string
  titulo: string
  descricao: string
  xp: number
  feito: number
  meta: number
  cumprida: boolean
}

export type SemanaXP = {
  inicio: string
  dias: number
  meta: number
  xp_meta: number
  meta_cumprida: boolean
  missoes: Missao[]
}

export type SemanaDaLiga = {
  inicio: string
  dias: number
  meta: number
  resultado: 'subiu' | 'manteve' | 'desceu'
  divisao: string
}

export type Liga = {
  divisao: string
  indice: number
  divisoes: string[]
  desce_com_falta_de: number
  historico: SemanaDaLiga[]
}

export type Conquista = {
  id: string
  titulo: string
  descricao: string
  icone: string
  feito: number
  meta: number
  desbloqueada: boolean
}

export type ResumoXP = {
  geral: Nivel
  patente: Patente
  atributos: ({ atributo: Atributo } & Nivel)[]
  semana: SemanaXP
  liga: Liga
  extrato: { atributo: Atributo; xp: number; motivo: string; detalhe: string; quando: string }[]
  conquistas?: Conquista[]
}

export type Credito = { atributo: Atributo; xp: number; motivo: string }

// Nome, origem e cor de cada atributo. A cor vem dos tokens (bg-forca, text-forca...).
export const ATRIBUTOS: Record<Atributo, { nome: string; origem: string; fundo: string; texto: string }> = {
  forca: { nome: 'Força', origem: 'Academia', fundo: 'bg-forca', texto: 'text-forca' },
  disciplina: { nome: 'Disciplina', origem: 'Metas e missões da semana', fundo: 'bg-disciplina', texto: 'text-disciplina' },
  riqueza: { nome: 'Riqueza', origem: 'Finanças', fundo: 'bg-riqueza', texto: 'text-riqueza' },
  mente: { nome: 'Mente', origem: 'Estudos e hobbies', fundo: 'bg-mente', texto: 'text-mente' },
  aventura: { nome: 'Aventura', origem: 'Viagens', fundo: 'bg-aventura', texto: 'text-aventura' },
}

// Atributos com módulo em uso. Os outros aparecem apagados, como objetivo (docs/ROADMAP.md).
export const ATIVOS: Atributo[] = ['forca', 'disciplina']

const MOTIVOS: Record<string, string> = {
  treino_concluido: 'Treino concluído',
  registro_exato: 'Registro série por série',
  recorde_pessoal: 'Recorde pessoal',
  missao_semanal: 'Missão da semana',
  meta_semanal: 'Meta da semana',
  atividade_extra: 'Atividade extra',
}

// detalhe: o nome da missão ou da meta, quando vier ("Missão da semana: Superar-se").
export function nomeDoMotivo(motivo: string, detalhe = ''): string {
  const nome = MOTIVOS[motivo] ?? motivo
  return detalhe ? `${nome}: ${detalhe}` : nome
}
