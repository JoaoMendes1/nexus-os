import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Estado } from '../academia/tipos'
import { Inicio } from './Inicio'

// Dados inventados.
const exercicio = {
  id: 7,
  nome: 'Agachamento de teste',
  grupo: 'Pernas',
  equipamento: null,
  unidade_carga: 'kg' as const,
  unidade_reps: 'reps' as const,
  incremento_kg: null,
  por_lado: false,
}
const treino = { id: 3, nome: 'Legs A', plano: 'Plano de teste' }
const estado: Estado = {
  sessao: null,
  proximo: treino,
  recomendacao: {
    treino,
    motivo: 'Faz 7 dias que você não treina pernas.',
    grupos: ['Pernas'],
    exercicios: [{ exercicio, alvo: { series: 4, reps_min: 8, reps_max: 10, carga_kg: 60, descanso_s: 150, notas: null }, ultima_vez: null, progressao: null }],
  },
  semana: [],
  treinos: [treino, { id: 4, nome: 'Pull A', plano: 'Plano de teste' }],
}

const chamadas: { url: string; metodo: string }[] = []

beforeEach(() => {
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET' })
    const corpo = url === '/api/xp' ? { geral: { nivel: 1, xp: 170, xp_no_nivel: 170, xp_do_nivel: 300 }, atributos: [], extrato: [] } : estado
    return new Response(JSON.stringify(corpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
})

it('responde "o que eu faço hoje": treino, porquê e exercícios com a meta', async () => {
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  expect(await screen.findByText('Treino de pernas')).toBeInTheDocument()
  expect(screen.getByText('Faz 7 dias que você não treina pernas.')).toBeInTheDocument()
  expect(screen.getByText('Agachamento de teste')).toBeInTheDocument()
  expect(screen.getByText(/4 séries de 8 a 10 · 60 kg/)).toBeInTheDocument()
  await waitFor(() => expect(screen.getAllByText('170').length).toBeGreaterThan(0))
})
