// Respostas de /api/xp (ver internal/xp).

export type Atributo = 'forca' | 'disciplina' | 'riqueza' | 'mente' | 'aventura'

export type Nivel = { nivel: number; xp: number; xp_no_nivel: number; xp_do_nivel: number }

export type ResumoXP = {
  geral: Nivel
  atributos: ({ atributo: Atributo } & Nivel)[]
  extrato: { atributo: Atributo; xp: number; motivo: string; quando: string }[]
}

export type Credito = { atributo: Atributo; xp: number; motivo: string }

// Nome, origem e cor de cada atributo. A cor vem dos tokens (bg-forca, text-forca...).
export const ATRIBUTOS: Record<Atributo, { nome: string; origem: string; fundo: string; texto: string }> = {
  forca: { nome: 'Força', origem: 'Academia', fundo: 'bg-forca', texto: 'text-forca' },
  disciplina: { nome: 'Disciplina', origem: 'Tarefas e hábitos', fundo: 'bg-disciplina', texto: 'text-disciplina' },
  riqueza: { nome: 'Riqueza', origem: 'Finanças', fundo: 'bg-riqueza', texto: 'text-riqueza' },
  mente: { nome: 'Mente', origem: 'Estudos e hobbies', fundo: 'bg-mente', texto: 'text-mente' },
  aventura: { nome: 'Aventura', origem: 'Viagens', fundo: 'bg-aventura', texto: 'text-aventura' },
}

// Atributos com módulo em uso. Os outros aparecem apagados, como objetivo (docs/ROADMAP.md).
export const ATIVOS: Atributo[] = ['forca']

const MOTIVOS: Record<string, string> = {
  treino_concluido: 'Treino concluído',
  registro_exato: 'Registro série por série',
  recorde_pessoal: 'Recorde pessoal',
}

export function nomeDoMotivo(motivo: string): string {
  return MOTIVOS[motivo] ?? motivo
}
