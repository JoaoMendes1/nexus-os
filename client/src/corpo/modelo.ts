import { SITIOS, type Sitio, type Valores } from './medidas'

// O corpo 3D sem nada de tela: lê o arquivo gerado por scripts/corpo/gerar.py, acha a
// mistura de variações que dá as medidas pedidas e devolve as posições dos vértices.

type Variacao = { indices: Uint16Array; deltas: Float32Array }
type Anel = {
  n: number
  // Cada ponto da fita já somado por variação: [base, músculo+, músculo-, gordura+, gordura-,
  // 14 locais, respiro, balanço], 3 números por ponto. Assim a fita acompanha o corpo sem
  // percorrer a malha.
  camadas: Float32Array[]
}

const MACROS = ['musculo+', 'musculo-', 'gordura+', 'gordura-'] as const
const RESPIRO = 1 + MACROS.length + SITIOS.length
const BALANCO = RESPIRO + 1

export type Mistura = {
  escala: number // altura da pessoa / altura do modelo
  musculo: number // -1 a 1
  gordura: number // -1 a 1
  local: Float32Array // quanto cada medida engrossa além disso, na ordem de SITIOS
}

type Cabecalho = {
  altura: number
  vertices: number
  triangulos: number
  passo_base: number
  passo_delta: number
  posicoes: number
  faces: number
  partes: number
  uv: number
  passo_uv: number
  relevo_cm: number
  gemeos: { n: number; pares: number }
  bermuda_de: number
  bermuda_ate: number
  macro: Record<string, { n: number; indices: number; deltas: number }>
  local: Record<string, { n: number; indices: number; deltas: number }>
  respiro: { n: number; indices: number; deltas: number }
  balanco: { n: number; indices: number; deltas: number }
  aneis: Record<string, { n: number; arestas: number; t: number }>
  grade: number[]
  tabela: number
}

export class Modelo {
  readonly altura: number
  readonly n: number
  readonly base: Float32Array
  readonly faces: Uint16Array
  readonly partes: Uint8Array // 0 pele, 1 pele que pode ser bermuda, 2 capacete, 3 tênis
  // Pele: lugar na imagem do relevo (0 a 1). Capacete e tênis: ângulo em volta e para cima, em
  // radianos, para o desenho deles sair no shader.
  readonly uv: Float32Array
  readonly relevoCm: number // quanto vale o branco da imagem do relevo
  readonly gemeos: Uint16Array // pares de vértices no mesmo ponto, um de cada lado de uma emenda
  readonly barra: [number, number] // altura em que a bermuda começa e termina, em cm
  readonly variacoes: Variacao[] // mesma ordem das camadas do anel, sem a base
  readonly aneis: Record<Sitio, Anel>
  private readonly grade: number[]
  private readonly tabela: Float32Array

  constructor(arquivo: ArrayBuffer) {
    const dv = new DataView(arquivo)
    if (dv.getUint32(0) !== 0x4e584331) throw new Error('modelo do corpo inválido')
    const tam = dv.getUint32(4, true)
    const c = JSON.parse(new TextDecoder().decode(new Uint8Array(arquivo, 8, tam))) as Cabecalho
    const dados = 8 + tam
    const n = c.vertices
    this.n = n
    this.altura = c.altura

    // Os números vêm separados por eixo (x x x, y y y, z z z), que comprime melhor.
    const vetores = (inicio: number, quantos: number, passo: number, dy = 0) => {
      const bruto = new Int16Array(arquivo, dados + inicio, quantos * 3)
      const v = new Float32Array(quantos * 3)
      for (let i = 0; i < quantos; i++) {
        v[i * 3] = bruto[i] * passo
        v[i * 3 + 1] = bruto[quantos + i] * passo + dy
        v[i * 3 + 2] = bruto[2 * quantos + i] * passo
      }
      return v
    }
    const variacao = (b: { n: number; indices: number; deltas: number }, passo = c.passo_delta): Variacao => ({
      indices: new Uint16Array(arquivo, dados + b.indices, b.n),
      deltas: vetores(b.deltas, b.n, passo),
    })

    this.base = vetores(c.posicoes, n, c.passo_base, 100)
    this.faces = new Uint16Array(arquivo, dados + c.faces, c.triangulos * 3)
    this.partes = new Uint8Array(arquivo, dados + c.partes, n)
    const uv = new Int16Array(arquivo, dados + c.uv, n * 2)
    this.uv = new Float32Array(n * 2)
    for (let i = 0; i < n; i++) {
      this.uv[i * 2] = uv[i] * c.passo_uv
      this.uv[i * 2 + 1] = uv[n + i] * c.passo_uv
    }
    this.relevoCm = c.relevo_cm
    this.gemeos = new Uint16Array(arquivo, dados + c.gemeos.pares, c.gemeos.n * 2)
    this.barra = [c.bermuda_de, c.bermuda_ate]
    this.variacoes = [
      ...MACROS.map((m) => variacao(c.macro[m])),
      ...SITIOS.map((s) => variacao(c.local[s])),
      variacao(c.respiro, c.passo_delta / 10),
      variacao(c.balanco),
    ]
    this.grade = c.grade
    this.tabela = new Float32Array(arquivo, dados + c.tabela, c.grade.length ** 2 * (SITIOS.length + 1))
    this.ordemTabela = Object.keys(c.aneis) as Sitio[]

    const densas = [this.base, ...this.variacoes.map((v) => this.densa(v))]
    this.aneis = Object.fromEntries(
      SITIOS.map((s) => {
        const a = c.aneis[s]
        const arestas = new Uint16Array(arquivo, dados + a.arestas, a.n * 2)
        const t = new Float32Array(arquivo, dados + a.t, a.n)
        const camadas = densas.map((d) => {
          const p = new Float32Array(a.n * 3)
          for (let i = 0; i < a.n; i++)
            for (let k = 0; k < 3; k++) {
              const x = d[arestas[i * 2] * 3 + k]
              p[i * 3 + k] = x + t[i] * (d[arestas[i * 2 + 1] * 3 + k] - x)
            }
          return p
        })
        return [s, { n: a.n, camadas }]
      }),
    ) as Record<Sitio, Anel>
  }
  private readonly ordemTabela: Sitio[]

  densa(v: Variacao): Float32Array {
    const d = new Float32Array(this.n * 3)
    for (let i = 0; i < v.indices.length; i++) d.set(v.deltas.subarray(i * 3, i * 3 + 3), v.indices[i] * 3)
    return d
  }
  get respiro() {
    return this.densa(this.variacoes[RESPIRO - 1])
  }
  get balanco() {
    return this.densa(this.variacoes[BALANCO - 1])
  }
  local(s: Sitio): Variacao {
    return this.variacoes[MACROS.length + SITIOS.indexOf(s)]
  }

  neutra(altura?: number): Mistura {
    return { escala: (altura ?? this.altura) / this.altura, musculo: 0, gordura: 0, local: new Float32Array(SITIOS.length) }
  }

  // Volume (litros) e contornos do modelo para um músculo e uma gordura, pela tabela.
  private estimar(m: number, g: number, saida: Float32Array) {
    const q = this.grade.length
    const col = SITIOS.length + 1
    const pos = (x: number) => Math.min(q - 1.0001, Math.max(0, ((x + 1) / 2) * (q - 1)))
    const [pm, pg] = [pos(m), pos(g)]
    const [im, ig] = [Math.floor(pm), Math.floor(pg)]
    const [fm, fg] = [pm - im, pg - ig]
    for (let k = 0; k < col; k++) {
      const v = (a: number, b: number) => this.tabela[(a * q + b) * col + k]
      saida[k] = (1 - fm) * ((1 - fg) * v(im, ig) + fg * v(im, ig + 1)) + fm * ((1 - fg) * v(im + 1, ig) + fg * v(im + 1, ig + 1))
    }
  }

  // Acha o corpo que tem estas medidas, em dois passos:
  //  1. músculo e gordura que mais se aproximam de tudo que foi medido (e do peso, pelo volume);
  //  2. cada parte medida engrossa ou afina até a fita dar o número exato.
  // Parte não medida fica como o passo 1 deixou. Lado medido sozinho vale para os dois.
  ajustar(valores: Valores): Mistura {
    const mix = this.neutra(valores.altura)
    const alvo = new Map<Sitio, number>()
    for (const s of SITIOS) {
      const v = valores[s] ?? (s.endsWith('_d') || s.endsWith('_e') ? valores[outroLado(s)] : undefined)
      if (v !== undefined) alvo.set(s, v / mix.escala)
    }
    const volume = valores.peso === undefined ? undefined : valores.peso / DENSIDADE / mix.escala ** 3
    if (alvo.size === 0 && volume === undefined) return mix

    let melhor = Infinity
    const est = new Float32Array(SITIOS.length + 1)
    for (let m = -1; m <= 1.0001; m += 0.05)
      for (let g = -1; g <= 1.0001; g += 0.05) {
        this.estimar(m, g, est)
        // O freio puxa para o corpo neutro quando há poucas medidas para decidir.
        let erro = 0.004 * (m * m + g * g)
        if (volume !== undefined) erro += ((est[0] / volume - 1) / 2) ** 2
        this.ordemTabela.forEach((s, i) => {
          const a = alvo.get(s)
          if (a !== undefined) erro += (est[i + 1] / a - 1) ** 2
        })
        if (erro < melhor) {
          melhor = erro
          mix.musculo = m
          mix.gordura = g
        }
      }

    // Uma faixa mexe um pouco na vizinha (braço e ombro), por isso as voltas.
    for (let volta = 0; volta < 12; volta++)
      for (const [s, a] of alvo) {
        const k = SITIOS.indexOf(s)
        const passo = a / this.contorno(s, mix) - 1
        mix.local[k] = Math.min(0.7, Math.max(-0.4, mix.local[k] + passo))
      }
    return mix
  }

  // Quanto a fita marca naquela parte do modelo, em cm do modelo (sem a escala da altura).
  contorno(s: Sitio, mix: Mistura): number {
    const p = this.pontosDoAnel(s, mix)
    let c = 0
    for (let i = 0, j = p.length - 3; i < p.length; j = i, i += 3) c += Math.hypot(p[i] - p[j], p[i + 1] - p[j + 1], p[i + 2] - p[j + 2])
    return c
  }

  pontosDoAnel(s: Sitio, mix: Mistura, respiro = 0, balanco = 0, saida?: Float32Array): Float32Array {
    const a = this.aneis[s]
    const p = saida ?? new Float32Array(a.n * 3)
    p.set(a.camadas[0])
    const pesos = pesosDe(mix)
    pesos.push(respiro, balanco)
    pesos.forEach((w, k) => {
      if (w === 0) return
      const d = a.camadas[k + 1]
      for (let i = 0; i < p.length; i++) p[i] += w * d[i]
    })
    return p
  }

  posicoes(mix: Mistura, saida: Float32Array) {
    saida.set(this.base)
    pesosDe(mix).forEach((w, k) => {
      if (w === 0) return
      const { indices, deltas } = this.variacoes[k]
      for (let i = 0; i < indices.length; i++) {
        const v = indices[i] * 3
        saida[v] += w * deltas[i * 3]
        saida[v + 1] += w * deltas[i * 3 + 1]
        saida[v + 2] += w * deltas[i * 3 + 2]
      }
    })
  }
}

// Densidade média do corpo, em kg por litro (com ar nos pulmões).
const DENSIDADE = 1.01

function pesosDe(m: Mistura): number[] {
  return [Math.max(0, m.musculo), Math.max(0, -m.musculo), Math.max(0, m.gordura), Math.max(0, -m.gordura), ...m.local]
}

export function outroLado(s: Sitio): Sitio {
  if (s.endsWith('_d')) return `${s.slice(0, -2)}_e` as Sitio
  if (s.endsWith('_e')) return `${s.slice(0, -2)}_d` as Sitio
  return s
}

export function interpolar(a: Mistura, b: Mistura, t: number): Mistura {
  const l = (x: number, y: number) => x + (y - x) * t
  return {
    escala: l(a.escala, b.escala),
    musculo: l(a.musculo, b.musculo),
    gordura: l(a.gordura, b.gordura),
    local: a.local.map((x, i) => l(x, b.local[i])),
  }
}

let guardado: Promise<Modelo> | null = null

// O arquivo é gzip por dentro: o navegador descomprime, sem depender do proxy.
export function carregarModelo(url: string): Promise<Modelo> {
  guardado ??= fetch(url)
    .then((r) => {
      if (!r.ok || !r.body) throw new Error('modelo do corpo não carregou')
      return new Response(r.body.pipeThrough(new DecompressionStream('gzip'))).arrayBuffer()
    })
    .then((b) => new Modelo(b))
    .catch((e: unknown) => {
      guardado = null // falhou por rede: a próxima abertura tenta de novo
      throw e
    })
  return guardado
}
