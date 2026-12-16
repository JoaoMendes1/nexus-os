import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Estado, ItemDoDia } from '../academia/tipos'
import { RegistrarTreino } from './RegistrarTreino'

// Dados inventados.
const base = { grupo: 'Pernas', equipamento: null, unidade_carga: 'kg' as const, unidade_reps: 'reps' as const, incremento_kg: null }
const agachamento = { ...base, id: 7, nome: 'Agachamento de teste', por_lado: false }
const legPress = { ...base, id: 8, nome: 'Leg press de teste', por_lado: true }
const alvo = { series: 3, reps_min: 8, reps_max: 12, carga_kg: null, descanso_s: 120, notas: null }
const modelo: ItemDoDia[] = [
  { exercicio: agachamento, alvo: { ...alvo, series: 4 }, ultima_vez: { data: '2026-12-08', series: [{ numero: 1, carga_kg: 60, reps: 10, rir: null }] }, progressao: null },
  { exercicio: legPress, alvo, ultima_vez: null, progressao: null },
]
const treino = { id: 3, nome: 'Legs A', plano: 'Plano de teste' }
const estado: Estado = { sessao: null, proximo: treino, recomendacao: null, semana: [], treinos: [treino] }

let enviado: unknown = null

beforeEach(() => {
  enviado = null
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    let corpo: unknown = estado
    if (url.startsWith('/api/academia/treinos-feitos/modelo')) corpo = { exercicios: modelo }
    if (url === '/api/academia/treinos-feitos') {
      enviado = JSON.parse(String(init?.body))
      corpo = { sessao_id: 1, data: '2026-12-16', series: 7, concluido: { creditos: [{ atributo: 'forca', xp: 120, motivo: 'treino' }], recordes: [] } }
    }
    return new Response(JSON.stringify(corpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
})

it('conta o treino todo de uma vez: "4 × 10 com 60" vira quatro séries, e o peso por lado vira o total', async () => {
  render(
    <MemoryRouter>
      <RegistrarTreino />
    </MemoryRouter>,
  )
  expect(await screen.findByText('Agachamento de teste')).toBeInTheDocument()
  // O peso da última vez já vem preenchido; as repetições, não.
  expect(screen.getAllByRole('textbox', { name: 'Peso (kg)' })[0]).toHaveValue('60')

  const reps = screen.getAllByRole('textbox', { name: 'Repetições' })
  fireEvent.change(reps[0], { target: { value: '10' } })
  fireEvent.change(reps[1], { target: { value: '10' } })
  fireEvent.change(screen.getByRole('textbox', { name: 'Kg de cada lado' }), { target: { value: '90' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar treino' }))

  expect(await screen.findByText('7 séries registradas')).toBeInTheDocument()
  const pedido = enviado as { treino_id: number; exercicios: { exercicio_id: number; series: { carga_kg: number; reps: number }[] }[] }
  expect(pedido.treino_id).toBe(3)
  expect(pedido.exercicios[0].series).toEqual(Array(4).fill({ carga_kg: 60, reps: 10 }))
  expect(pedido.exercicios[1].series).toEqual(Array(3).fill({ carga_kg: 180, reps: 10 }))
})

it('não salva exercício sem repetições nem peso; "Não fiz" tira ele do treino', async () => {
  render(
    <MemoryRouter>
      <RegistrarTreino />
    </MemoryRouter>,
  )
  await screen.findByText('Leg press de teste')
  fireEvent.change(screen.getAllByRole('textbox', { name: 'Repetições' })[0], { target: { value: '10' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar treino' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Leg press de teste')
  expect(enviado).toBeNull()

  fireEvent.click(screen.getAllByRole('checkbox', { name: 'Não fiz' })[1])
  fireEvent.click(screen.getByRole('button', { name: 'Salvar treino' }))
  await screen.findByText('7 séries registradas')
  expect((enviado as { exercicios: unknown[] }).exercicios).toHaveLength(1)
})
