import { expect, it } from 'vitest'
import { marcasDoEixo, rotulosDoEixoX } from './escala'

it('marcas do eixo são redondas e cobrem os valores', () => {
  expect(marcasDoEixo(40, 45)).toEqual([40, 42, 44, 46])
  expect(marcasDoEixo(37.5, 60)).toEqual([30, 40, 50, 60])
  const iguais = marcasDoEixo(50, 50)
  expect(iguais[0]).toBeLessThan(50)
  expect(iguais[iguais.length - 1]).toBeGreaterThan(50)
})

it('rótulos do eixo X não se encostam e mantêm o primeiro e o último', () => {
  expect(rotulosDoEixoX([0, 10, 20, 100, 200], 50)).toEqual([0, 3, 4])
  expect(rotulosDoEixoX([0, 300], 50)).toEqual([0, 1])
  expect(rotulosDoEixoX([0], 50)).toEqual([0])
})
