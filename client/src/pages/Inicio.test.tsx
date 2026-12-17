import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Estado } from '../academia/tipos'
import type { ResumoXP } from '../xp/tipos'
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

const resumoXP: ResumoXP = {
  geral: { nivel: 1, xp: 170, xp_no_nivel: 170, xp_do_nivel: 300 },
  patente: { rank: 'F', titulo: 'Iniciante', nivel_minimo: 1, proxima: { rank: 'E', titulo: 'Aprendiz', nivel_minimo: 5 } },
  atributos: [],
  semana: {
    inicio: '2026-12-14',
    dias: 3,
    meta: 4,
    xp_meta: 150,
    meta_cumprida: false,
    missoes: [
      { id: 'superar', titulo: 'Superar-se', descricao: 'Bata 1 recorde pessoal', xp: 60, feito: 1, meta: 1, cumprida: true },
      { id: 'regua', titulo: 'Subir a régua', descricao: 'Melhore 3 exercícios', xp: 70, feito: 2, meta: 3, cumprida: false },
    ],
  },
  liga: {
    divisao: 'Prata',
    indice: 1,
    divisoes: ['Bronze', 'Prata', 'Ouro', 'Platina', 'Diamante'],
    desce_com_falta_de: 2,
    historico: [{ inicio: '2026-12-07T00:00:00-03:00', dias: 5, meta: 4, resultado: 'subiu', divisao: 'Prata' }],
  },
  extrato: [{ atributo: 'disciplina', xp: 60, motivo: 'missao_semanal', detalhe: 'Superar-se', quando: '2026-12-16T10:00:00-03:00' }],
}

const chamadas: { url: string; metodo: string }[] = []

beforeEach(() => {
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET' })
    const corpo = url === '/api/xp' ? resumoXP : estado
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

it('mostra a patente, a liga e as missões da semana com o progresso', async () => {
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  expect(await screen.findByText('Iniciante')).toBeInTheDocument()
  expect(screen.getByText(/E no nível 5/)).toBeInTheDocument()
  expect(screen.getByText(/Liga Prata/)).toBeInTheDocument()
  expect(screen.getByText('Falta 1 dia para subir para Ouro.')).toBeInTheDocument()
  expect(screen.getByText('(cumprida)')).toBeInTheDocument()
  expect(screen.getByRole('progressbar', { name: 'Progresso: Subir a régua' })).toHaveAttribute('aria-valuenow', '2')
  expect(screen.getByText('Missão da semana: Superar-se')).toBeInTheDocument()
})
