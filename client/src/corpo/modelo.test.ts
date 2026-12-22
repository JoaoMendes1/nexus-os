// @vitest-environment node
import { readFileSync } from 'node:fs'
import { gunzipSync } from 'node:zlib'
import { describe, expect, it } from 'vitest'
import { SITIOS, type Valores } from './medidas'
import { Modelo } from './modelo'

const bruto = gunzipSync(readFileSync(new URL('./modelo/corpo.bin', import.meta.url)))
const modelo = new Modelo(bruto.buffer.slice(bruto.byteOffset, bruto.byteOffset + bruto.byteLength) as ArrayBuffer)

// Medidas inventadas: três corpos bem diferentes.
const CORPOS: Record<string, Valores> = {
  magro: { altura: 182, peso: 64, pescoco: 35, ombros: 108, peito: 87, cintura: 70, abdomen: 74, quadril: 88, braco_d: 28, braco_e: 27.5, antebraco_d: 25, antebraco_e: 24.5, coxa_d: 48, coxa_e: 48, panturrilha_d: 34, panturrilha_e: 34 },
  forte: { altura: 176, peso: 88, pescoco: 41, ombros: 130, peito: 110, cintura: 84, abdomen: 88, quadril: 102, braco_d: 41, braco_e: 40, antebraco_d: 32, antebraco_e: 31.5, coxa_d: 62, coxa_e: 61, panturrilha_d: 40, panturrilha_e: 39.5 },
  pesado: { altura: 170, peso: 112, pescoco: 43, ombros: 128, peito: 118, cintura: 112, abdomen: 120, quadril: 116, braco_d: 38, braco_e: 38, antebraco_d: 30, antebraco_e: 30, coxa_d: 66, coxa_e: 66, panturrilha_d: 43, panturrilha_e: 43 },
}

describe('Modelo', () => {
  for (const [nome, v] of Object.entries(CORPOS)) {
    it(`corpo ${nome}: a fita no boneco marca o que foi medido`, () => {
      const mix = modelo.ajustar(v)
      for (const s of SITIOS) expect(modelo.contorno(s, mix) * mix.escala, s).toBeCloseTo(v[s]!, 0)
    })
  }

  it('a emenda do mapa não abre quando o corpo muda', () => {
    const p = new Float32Array(modelo.n * 3)
    modelo.posicoes(modelo.ajustar(CORPOS.pesado), p)
    const { gemeos } = modelo
    let maior = 0
    for (let i = 0; i < gemeos.length; i += 2) for (let k = 0; k < 3; k++) maior = Math.max(maior, Math.abs(p[gemeos[i] * 3 + k] - p[gemeos[i + 1] * 3 + k]))
    expect(maior).toBeLessThan(0.05)
  })

  it('sem medida nenhuma, é o corpo neutro', () => {
    const mix = modelo.ajustar({})
    expect(mix.escala).toBe(1)
    expect(mix.local.every((x) => x === 0)).toBe(true)
  })

  it('lado medido sozinho vale para os dois', () => {
    const mix = modelo.ajustar({ altura: 175, braco_d: 38 })
    expect(modelo.contorno('braco_e', mix) * mix.escala).toBeCloseTo(38, 0)
  })

  it('só o peso já muda o corpo', () => {
    expect(modelo.ajustar({ altura: 175, peso: 110 }).gordura).toBeGreaterThan(modelo.ajustar({ altura: 175, peso: 60 }).gordura)
  })
})
