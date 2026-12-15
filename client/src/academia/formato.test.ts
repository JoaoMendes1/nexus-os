import { expect, it } from 'vitest'
import { formatarCarga, formatarTempo, lerNumero, resumirSerie } from './formato'
import { sugerir } from './sugestao'
import type { Exercicio, ExercicioDaSessao } from './tipos'

// Dados inventados.
const barra: Exercicio = {
  id: 1,
  nome: 'Supino de teste',
  grupo: null,
  equipamento: null,
  unidade_carga: 'kg',
  unidade_reps: 'reps',
  incremento_kg: null,
  por_lado: true,
}
const polia: Exercicio = { ...barra, id: 2, por_lado: false }
const prancha: Exercicio = { ...barra, id: 3, por_lado: false, unidade_carga: 'peso_corporal', unidade_reps: 'segundos' }

it('carga por lado mostra o lado e o total', () => {
  expect(formatarCarga(60, barra)).toBe('30 kg por lado (60 kg)')
  expect(formatarCarga(34.5, polia)).toBe('34,5 kg')
  expect(formatarCarga(null, polia)).toBeNull()
  expect(formatarCarga(null, prancha)).toBe('peso do corpo')
})

it('resumo da série não inventa o que não foi informado', () => {
  expect(resumirSerie({ numero: 1, carga_kg: 60, reps: 10, rir: null }, barra)).toBe('30/lado × 10')
  expect(resumirSerie({ numero: 1, carga_kg: 37.5, reps: null, rir: null }, polia)).toBe('37,5 kg')
  expect(resumirSerie({ numero: 1, carga_kg: null, reps: 45, rir: null }, prancha)).toBe('× 45 s')
})

it('lê número com vírgula ou ponto; vazio é não informado', () => {
  expect(lerNumero('37,5')).toBe(37.5)
  expect(lerNumero(' 40 ')).toBe(40)
  expect(lerNumero('')).toBeNull()
  expect(lerNumero('abc')).toBeNull()
})

it('tempo em minutos e segundos', () => {
  expect(formatarTempo(90)).toBe('1:30')
  expect(formatarTempo(0.2)).toBe('0:01')
  expect(formatarTempo(-3)).toBe('0:00')
})

function item(parcial: Partial<ExercicioDaSessao>): ExercicioDaSessao {
  return { id: 1, posicao: 1, exercicio: polia, substituiu: null, alvo: null, series: [], ultima_vez: null, ...parcial }
}

it('sugestão repete a última série de hoje, senão usa o plano ou a última vez', () => {
  const alvo = { series: 3, reps_min: 8, reps_max: 12, carga_kg: 40, descanso_s: null, notas: null }
  const ultimaVez = { data: '2026-12-01T10:00:00Z', series: [{ numero: 1, carga_kg: 35, reps: 10, rir: null }] }

  expect(sugerir(item({ alvo, ultima_vez: ultimaVez, series: [{ id: 9, numero: 1, carga_kg: 42.5, reps: 9, rir: 1 }] }))).toEqual({
    cargaKg: 42.5,
    reps: 9,
  })
  expect(sugerir(item({ alvo, ultima_vez: ultimaVez }))).toEqual({ cargaKg: 40, reps: null })
  expect(sugerir(item({ ultima_vez: ultimaVez }))).toEqual({ cargaKg: 35, reps: null })
  expect(sugerir(item({}))).toEqual({ cargaKg: null, reps: null })
})
