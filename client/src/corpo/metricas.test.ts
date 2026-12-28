import { expect, it } from 'vitest'
import { calcularMetricas } from './metricas'

// Dados inventados.

it('calcula V-taper, cintura/quadril, estimativa de gordura e assimetrias', () => {
  const m = calcularMetricas({
    altura: 180,
    pescoco: 38,
    ombros: 120,
    cintura: 84,
    abdomen: 88,
    quadril: 100,
    coxa_d: 55,
    coxa_e: 53,
    braco_d: 36,
    braco_e: 35.5,
  })
  expect(m.vTaper).toEqual({ valor: 1.43, faixa: 'Equilibrado' })
  expect(m.cinturaQuadril).toBe(0.84)
  expect(m.gordura).not.toBeNull()
  expect(m.gordura!.usouCintura).toBe(false)
  expect(m.gordura!.percentual).toBeGreaterThan(10)
  expect(m.gordura!.percentual).toBeLessThan(25)
  expect(m.faltamGordura).toEqual([])
  // Coxa tem 2 cm de diferença (entra); braço tem 0,5 cm (abaixo de 1 cm, não entra).
  expect(m.assimetrias).toEqual([
    { nome: 'Coxas', direito: 55, esquerdo: 53, diferenca: 2, maior: 'direito', sitioMenor: 'coxa_e' },
  ])
})

it('informa o que falta para estimar % de gordura e usa cintura como reserva', () => {
  const semPescoco = calcularMetricas({ altura: 180, cintura: 85 })
  expect(semPescoco.gordura).toBeNull()
  expect(semPescoco.faltamGordura).toEqual(['pescoco'])

  const comCintura = calcularMetricas({ altura: 180, pescoco: 38, cintura: 85 })
  expect(comCintura.gordura?.usouCintura).toBe(true)
})
