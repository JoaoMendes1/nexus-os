import { expect, it } from 'vitest'
import { dataRelativa, duracaoEstimada, formatarCarga, formatarDescanso, formatarMeta, formatarTempo, lerNumero, listarGrupos, resumirSerie, usaAnilhas } from './formato'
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

const halter: Exercicio = { ...barra, id: 4, nome: 'Supino inclinado com halteres' }

it('carga por lado: halter mostra a de cada mão; barra, o lado e o total', () => {
  expect(formatarCarga(52, halter)).toBe('26 kg em cada halter')
  expect(formatarCarga(60, barra)).toBe('30 kg de cada lado (60 kg no total)')
  expect(formatarCarga(34.5, polia)).toBe('34,5 kg')
  expect(formatarCarga(null, polia)).toBeNull()
  expect(formatarCarga(null, prancha)).toBe('peso do corpo')
})

it('resumo da série não inventa o que não foi informado', () => {
  expect(resumirSerie({ carga_kg: 60, reps: 10 }, barra)).toBe('30 kg × 10')
  expect(resumirSerie({ carga_kg: 37.5, reps: null }, polia)).toBe('37,5 kg')
  expect(resumirSerie({ carga_kg: null, reps: 45 }, prancha)).toBe('45 s')
  expect(resumirSerie({ carga_kg: null, reps: 8 }, polia)).toBe('8 repetições')
})

it('meta do plano por extenso, sem abreviação', () => {
  expect(formatarMeta({ series: 3, reps_min: 8, reps_max: 10 }, polia)).toBe('3 séries de 8 a 10')
  expect(formatarMeta({ series: 3, reps_min: 8, reps_max: 10 }, polia, true)).toBe('3 séries de 8 a 10 repetições')
  expect(formatarMeta({ series: 3, reps_min: 10, reps_max: 10 }, polia)).toBe('3 séries de 10')
  expect(formatarMeta({ series: 2, reps_min: 30, reps_max: 45 }, prancha)).toBe('2 vezes de 30 a 45 segundos')
  expect(formatarDescanso(150)).toBe('2 min e meio')
  expect(formatarDescanso(75)).toBe('1 min e 15 s')
  expect(formatarDescanso(60)).toBe('1 min')
  expect(listarGrupos(['Peito', 'Ombros', 'Tríceps'])).toBe('peito, ombros e tríceps')
  expect(duracaoEstimada([{ series: 4, descanso_s: 150 }, { series: 3, descanso_s: 75 }])).toBe('uns 20 min')
})

it('data relativa até uma semana', () => {
  const agora = new Date(2026, 2, 17, 15)
  expect(dataRelativa('2026-03-17', agora)).toBe('hoje')
  expect(dataRelativa('2026-03-16', agora)).toBe('ontem')
  expect(dataRelativa('2026-03-14', agora)).toBe('há 3 dias')
  expect(dataRelativa('2026-03-01', agora)).toBe('01/03')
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
  return { id: 1, posicao: 1, exercicio: polia, substituiu: null, alvo: null, series: [], ultima_vez: null, progressao: null, ...parcial }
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

it('anilhas só onde o exercício pode levar anilha', () => {
  const usa = (nome: string, equipamento: string | null = null) => usaAnilhas({ nome, equipamento })
  expect(usa('Elevação lateral no cabo', 'Polia')).toBe(false)
  expect(usa('Tríceps barra na polia')).toBe(false)
  expect(usa('Supino com halteres')).toBe(false)
  expect(usa('Supino reto com barra')).toBe(true)
  expect(usa('Agachamento')).toBe(true)
  expect(usa('Puxada articulada', 'Máquina, anilhas')).toBe(true)
})
