import type { Plato } from '../progresso/tipos'
import type { Credito } from '../xp/tipos'

// Tipos das respostas de /api/academia (ver internal/academia/tipos.go). null = não informado.

export type UnidadeCarga = 'kg' | 'peso_corporal'
export type UnidadeReps = 'reps' | 'segundos'

export type Exercicio = {
  id: number
  nome: string
  grupo: string | null
  musculos_secundarios?: string[]
  equipamento: string | null
  unidade_carga: UnidadeCarga
  unidade_reps: UnidadeReps
  incremento_kg: number | null
  por_lado: boolean
  video_url?: string | null
  notas_setup?: string | null
  instrucoes?: string | null
  tem_foto?: boolean
}

export type Serie = {
  id: number
  numero: number
  carga_kg: number | null
  reps: number | null
  rir: number | null
  aquecimento?: boolean
}

export type SerieAnterior = Omit<Serie, 'id'>

export type Alvo = {
  series: number
  reps_min: number
  reps_max: number
  carga_kg: number | null
  descanso_s: number | null
  notas: string | null
}

export type MemoriaCurta = {
  id: number
  tipo: string
  titulo: string
  texto: string
  data: string
}

// O que já foi feito num exercício próximo, quando este ainda não tem peso no histórico.
export type Parecido = { exercicio: Exercicio; ultima_vez: { data: string; series: SerieAnterior[] } }

// Por que um exercício sai do treino: o músculo já tem séries demais.
export type Corte = { musculo: string; porque: string }

// Um músculo que passou do ponto (frase pronta do servidor).
export type Excesso = { musculo: string; series: number; limite: number; texto: string; na_semana?: boolean }

export type ExercicioDaSessao = {
  id: number
  posicao: number
  exercicio: Exercicio
  substituiu: { id: number; nome: string } | null
  alvo: Alvo | null
  // Veio de outro treino da semana, onde ficou faltando.
  reposicao?: boolean
  // Hoje tem menos séries que o plano, e a carga não sobe.
  leve?: boolean
  // Motivo de ter pulado (ou parado no meio); null quando não pulou.
  pulado?: string | null
  // Quem pulou foi o app, por excesso de séries do músculo.
  tirado?: boolean
  // O app sugere deixar de fora hoje.
  tirar?: Corte
  // O músculo passou do ponto, sem nada que valha tirar.
  excesso?: Excesso
  // O que foi anotado neste exercício hoje; as de outros dias vêm em `memorias`.
  observacao?: string | null
  series: Serie[]
  ultima_vez: { data: string; series: SerieAnterior[] } | null
  progressao: Progressao | null
  parecido?: Parecido | null
  memorias?: MemoriaCurta[]
  // Substitutos já aprovados; só enquanto não tem série.
  trocas?: Troca[]
  // Não melhora há alguns treinos: o que tentar hoje.
  parado?: Pick<Plato, 'causa' | 'sugestao'>
}

// exercicio_id null: ainda não está no catálogo, e escolher cadastra.
export type Troca = { exercicio_id: number | null; nome: string; motivo: string }

export type SessaoAtual = {
  id: number
  iniciada_em: string
  treino: string | null
  exercicios: ExercicioDaSessao[]
}

export type TreinoDoPlano = { id: number; nome: string; plano: string }

export type Recorde = { exercicio_id: number; exercicio: string; carga_kg: number | null; reps: number; tipo: 'carga' | 'reps' }

// Um exercício do treino recomendado, com a meta, antes de o treino começar.
export type ItemDoDia = {
  exercicio: Exercicio
  alvo: Alvo
  ultima_vez: { data: string; series: SerieAnterior[] } | null
  progressao: Progressao | null
  parecido?: Parecido | null
  // Entra na versão curta do treino.
  na_curta?: boolean
  // Quantas séries fazer na versão leve.
  series_leves?: number
  // Volta aos poucos depois de uma lesão: já vem com menos séries.
  segurar_carga?: boolean
  // Não é deste treino: ficou faltando em outro da semana e volta hoje.
  repor?: { treino: string; data: string }
  // Fica fora de hoje, a não ser que a pessoa queira fazer.
  tirar?: Corte
}

// Um exercício que ficou sem terminar nesta semana e o que fazer com ele (decidido no servidor).
export type ExercicioFaltando = {
  exercicio_id: number
  nome: string
  grupo: string
  treino: string
  data: string
  series_do_plano: number
  series_que_faltaram: number
  destino: 'repor' | 'coberto' | 'passar' | 'dor'
  porque: string
  // Só com destino "repor".
  em: { data: string; treino: string; series: number } | null
}

export type Reposicao = { frase: string; exercicios: ExercicioFaltando[] }

// Escolhas de quem começa um treino do plano.
export type ComoComecar = { curto?: boolean; semReposicao?: boolean; leve?: boolean; semEnxugar?: boolean }

// O treino do dia: qual, por quê (frase pronta) e o que fazer em cada exercício.
export type Recomendacao = {
  treino: TreinoDoPlano
  // O dia da recomendação (AAAA-MM-DD): hoje, ou o próximo dia de treino quando hoje já teve um.
  data?: string
  motivo: string
  grupos: string[]
  exercicios: ItemDoDia[]
  // Exercícios do plano fora do treino de hoje, por grupo em pausa.
  cortados?: string[]
  excessos?: Excesso[]
  // Duração da versão curta; null quando ela quase não economiza tempo.
  minutos_curta?: number | null
  // Treino normal, leve ou descanso, com o porquê.
  prontidao?: { nivel: 'normal' | 'leve' | 'descansar'; titulo: string; porque: string }
}

// O que já foi treinado hoje, lido do banco: igual ao fechar o app e voltar.
export type TreinoDeHoje = {
  treinos: string[]
  grupos: string[]
  // null quando registrado depois, sem duração real.
  minutos: number | null
  series: number
  creditos: Credito[]
  recordes: Recorde[]
}

export type Estado = {
  sessao: SessaoAtual | null
  // O treino recomendado para hoje (o mesmo de recomendacao.treino).
  proximo: TreinoDoPlano | null
  // Só sem treino aberto.
  recomendacao: Recomendacao | null
  // Com ele, a recomendação é a do próximo dia de treino.
  feito?: TreinoDeHoje | null
  // Só sem treino aberto; null quando nada ficou faltando na semana.
  reposicao?: Reposicao | null
  // Treinos concluídos desde segunda-feira, com a data (AAAA-MM-DD).
  semana: { data: string; treino: string | null }[]
  treinos: TreinoDoPlano[]
  // Só na resposta de concluir: o que o treino rendeu.
  concluido?: { creditos: Credito[]; recordes: Recorde[] }
}

export type NovoExercicio = {
  nome: string
  grupo?: string | null
  musculos_secundarios?: string[]
  equipamento?: string | null
  unidade_carga: UnidadeCarga
  unidade_reps: UnidadeReps
  incremento_kg: number | null
  por_lado: boolean
  video_url?: string | null
  notas_setup?: string | null
  instrucoes?: string | null
}

export type ValoresSerie = { carga_kg: number | null; reps: number | null; rir: number | null; aquecimento?: boolean }

// Progressão dupla, calculada no servidor a partir da última vez e da faixa do plano.
export type Progressao = {
  acao: 'subir' | 'manter'
  carga_anterior_kg: number
  // null ao subir sem incremento cadastrado: o app não adivinha o próximo peso.
  carga_kg: number | null
  reps_alvo: number
}

// Treino contado depois de feito (POST /treinos-feitos).
// rir só vai quando já existia (edição): a tela não pede, mas também não apaga.
export type SerieFeita = { carga_kg: number | null; reps: number | null; rir?: number | null; aquecimento?: boolean }
export type PedidoTreinoFeito = {
  treino_id: number | null
  data: string
  notas: string
  exercicios: { exercicio_id: number; series: SerieFeita[] }[]
}
export type TreinoFeito = {
  sessao_id: number
  data: string
  series: number
  concluido: { creditos: Credito[]; recordes: Recorde[] }
}

// Treino concluído aberto para editar (GET /treinos-feitos/{id}).
export type TreinoParaEditar = {
  sessao_id: number
  data: string
  treino_id: number | null
  treino: string | null
  importado: boolean
  notas: string | null
  exercicios: { exercicio: Exercicio; notas: string | null; series: SerieAnterior[] }[]
}
export type TreinoEditado = { sessao_id: number; data: string; series: number }

// Séries de um exercício num treino já concluído, para responder quanto ainda sobrava.
export type SobrasDoExercicio = {
  exercicio: Exercicio
  data: string
  series: { id: number; carga_kg: number | null; reps: number | null; rir: number | null }[]
}
