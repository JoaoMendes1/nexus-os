// As medidas do corpo: nomes, ordem, limites e como tirar cada uma. As chaves são as mesmas
// do servidor (internal/corpo) e do modelo 3D (scripts/corpo/gerar.py).

export const SITIOS = [
  'pescoco',
  'ombros',
  'peito',
  'cintura',
  'abdomen',
  'quadril',
  'braco_d',
  'braco_e',
  'antebraco_d',
  'antebraco_e',
  'coxa_d',
  'coxa_e',
  'panturrilha_d',
  'panturrilha_e',
] as const
export type Sitio = (typeof SITIOS)[number]
export type Medida = Sitio | 'altura' | 'peso'
export type Valores = Partial<Record<Medida, number>>

export type InfoMedida = {
  nome: string
  // Nome curto, para a etiqueta ao lado do corpo no celular.
  curto: string
  unidade: 'cm' | 'kg'
  min: number
  max: number
  como: string
}

const BRACO = 'Braço dobrado e contraído (pose de bíceps, cotovelo em 90°), no ponto mais alto. Se preferir medir relaxado, vale também — o importante é medir sempre do mesmo jeito.'
const ANTEBRACO = 'Braço esticado e mão fechada, logo abaixo do cotovelo, na parte mais grossa.'
const COXA = 'Em pé, peso nas duas pernas, na parte mais grossa, logo abaixo do glúteo.'
const PANTURRILHA = 'Em pé, com o pé inteiro no chão, na parte mais grossa.'

export const INFO: Record<Medida, InfoMedida> = {
  altura: { nome: 'Altura', curto: 'Altura', unidade: 'cm', min: 100, max: 230, como: 'Descalço, costas e calcanhares na parede, olhando para a frente.' },
  peso: { nome: 'Peso', curto: 'Peso', unidade: 'kg', min: 25, max: 300, como: 'De manhã, depois do banheiro e antes de comer.' },
  pescoco: { nome: 'Pescoço', curto: 'Pescoço', unidade: 'cm', min: 20, max: 70, como: 'No meio do pescoço, logo abaixo do pomo de adão, sem apertar.' },
  ombros: { nome: 'Ombros', curto: 'Ombros', unidade: 'cm', min: 70, max: 190, como: 'Braços soltos, fita dando a volta na parte mais larga dos ombros.' },
  peito: { nome: 'Peito', curto: 'Peito', unidade: 'cm', min: 55, max: 190, como: 'Na linha dos mamilos, fita reta nas costas, depois de soltar o ar.' },
  cintura: { nome: 'Cintura', curto: 'Cintura', unidade: 'cm', min: 45, max: 200, como: 'Na parte mais fina do tronco, acima do umbigo (abaixo das costelas), sem encolher a barriga.' },
  abdomen: { nome: 'Abdômen', curto: 'Abdômen', unidade: 'cm', min: 45, max: 210, como: 'Na altura do umbigo (linha da barriga), com ela relaxada.' },
  quadril: { nome: 'Quadril', curto: 'Quadril', unidade: 'cm', min: 55, max: 210, como: 'Pés juntos, na parte mais larga do glúteo.' },
  braco_d: { nome: 'Braço direito', curto: 'Braço D', unidade: 'cm', min: 14, max: 75, como: BRACO },
  braco_e: { nome: 'Braço esquerdo', curto: 'Braço E', unidade: 'cm', min: 14, max: 75, como: BRACO },
  antebraco_d: { nome: 'Antebraço direito', curto: 'Antebr. D', unidade: 'cm', min: 12, max: 60, como: ANTEBRACO },
  antebraco_e: { nome: 'Antebraço esquerdo', curto: 'Antebr. E', unidade: 'cm', min: 12, max: 60, como: ANTEBRACO },
  coxa_d: { nome: 'Coxa direita', curto: 'Coxa D', unidade: 'cm', min: 25, max: 110, como: COXA },
  coxa_e: { nome: 'Coxa esquerda', curto: 'Coxa E', unidade: 'cm', min: 25, max: 110, como: COXA },
  panturrilha_d: { nome: 'Panturrilha direita', curto: 'Pant. D', unidade: 'cm', min: 18, max: 75, como: PANTURRILHA },
  panturrilha_e: { nome: 'Panturrilha esquerda', curto: 'Pant. E', unidade: 'cm', min: 18, max: 75, como: PANTURRILHA },
}

// Grupos do formulário, na ordem de quem passa a fita de cima para baixo.
export const GRUPOS_DO_FORMULARIO: { titulo: string; medidas: Medida[] }[] = [
  { titulo: 'Geral', medidas: ['peso', 'altura'] },
  { titulo: 'Tronco', medidas: ['pescoco', 'ombros', 'peito', 'cintura', 'abdomen', 'quadril'] },
  { titulo: 'Braços', medidas: ['braco_d', 'braco_e', 'antebraco_d', 'antebraco_e'] },
  { titulo: 'Pernas', medidas: ['coxa_d', 'coxa_e', 'panturrilha_d', 'panturrilha_e'] },
]

export type Registro = { data: string; valores: Valores }

// O corpo num dia: a última medida conhecida de cada parte até ali. Quem mede só o braço hoje
// não perde a cintura da semana passada.
export function valoresAte(registros: Registro[], data: string): Valores {
  const v: Valores = {}
  for (const r of registros) if (r.data <= data) Object.assign(v, r.valores)
  return v
}

export function historicoDe(registros: Registro[], medida: Medida): { data: string; valor: number }[] {
  return registros.flatMap((r) => (r.valores[medida] === undefined ? [] : [{ data: r.data, valor: r.valores[medida] }]))
}

// Diferença entre a última medida e a anterior, até a data. Nulo com uma medida só.
export function variacao(registros: Registro[], medida: Medida, ate: string): { desde: string; delta: number } | null {
  const h = historicoDe(registros, medida).filter((p) => p.data <= ate)
  if (h.length < 2) return null
  const anterior = h[h.length - 2]
  return { desde: anterior.data, delta: Math.round((h[h.length - 1].valor - anterior.valor) * 100) / 100 }
}
