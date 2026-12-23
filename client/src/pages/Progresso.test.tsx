import { fireEvent, render, screen } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { ItemDoProgresso, ProgressoDoExercicio } from '../progresso/tipos'
import { Progresso } from './Progresso'

// Dados inventados.
const exercicio = {
  id: 5,
  nome: 'Remada de teste',
  grupo: null,
  equipamento: null,
  unidade_carga: 'kg' as const,
  unidade_reps: 'reps' as const,
  incremento_kg: null,
  por_lado: false,
}

const lista: ItemDoProgresso[] = [
  { exercicio, treinos: 2, ultima_vez: '2026-12-10T12:00:00Z', melhor: { carga_kg: 45, reps: 10 }, primeira_carga_kg: 40, reps_na_estreia: 10 },
]

const detalhe: ProgressoDoExercicio = {
  exercicio,
  treinos: [
    { sessao_id: 1, data: '2026-12-05T12:00:00Z', treino: 'Treino A', importado: true, series: [{ carga_kg: 40, reps: 10 }], melhor: { carga_kg: 40, reps: 10 }, recorde: null },
    {
      sessao_id: 2,
      data: '2026-12-10T12:00:00Z',
      treino: null,
      importado: false,
      series: [{ carga_kg: 45, reps: 10 }, { carga_kg: 45, reps: 8 }],
      melhor: { carga_kg: 45, reps: 10 },
      recorde: { exercicio_id: 5, exercicio: 'Remada de teste', carga_kg: 45, reps: 10, tipo: 'carga' },
    },
  ],
  recordes: [{ reps: 10, carga_kg: 45, data: '2026-12-10T12:00:00Z' }],
}

let respostas: Record<string, unknown> = {}

beforeEach(() => {
  respostas = {}
  vi.stubGlobal('fetch', async (url: string) => {
    const corpo = respostas[url]
    return new Response(JSON.stringify(corpo ?? { erro: 'não encontrado' }), {
      status: corpo ? 200 : 404,
      headers: { 'Content-Type': 'application/json' },
    })
  })
})

function abrir(caminho: string) {
  const router = createMemoryRouter(
    [
      { path: '/progresso', element: <Progresso /> },
      { path: '/progresso/:exercicio', element: <Progresso /> },
    ],
    { initialEntries: [caminho] },
  )
  render(<RouterProvider router={router} />)
}

it('sem treino concluído, explica o que falta', async () => {
  respostas['/api/academia/progresso'] = { exercicios: [] }
  abrir('/progresso')
  expect(await screen.findByText('Sem histórico ainda')).toBeInTheDocument()
})

it('lista os exercícios com a melhor marca por extenso e quanto subiu', async () => {
  respostas['/api/academia/progresso'] = { exercicios: lista }
  abrir('/progresso')
  const link = await screen.findByRole('link', { name: /Remada de teste/ })
  expect(link).toHaveAttribute('href', '/progresso/5')
  expect(link).toHaveTextContent('Melhor: 45 kg · 10 repetições')
  expect(link).toHaveTextContent('2 treinos')
  expect(link).toHaveTextContent('+5 kg')
})

it('detalhe mostra recordes e histórico do mais novo para o mais antigo', async () => {
  respostas['/api/academia/progresso'] = { exercicios: lista }
  respostas['/api/academia/progresso/5'] = detalhe
  abrir('/progresso/5')
  expect(await screen.findByRole('heading', { name: 'Remada de teste' })).toBeInTheDocument()
  expect(screen.getByRole('cell', { name: '45 kg' })).toBeInTheDocument()
  const itens = screen.getByRole('region', { name: 'Últimos treinos' }).querySelectorAll('li')
  expect(itens[0]).toHaveTextContent('Treino livre')
  expect(itens[0]).toHaveTextContent('Recorde')
  expect(itens[1]).toHaveTextContent('Treino A')
  expect(itens[1]).toHaveTextContent('40 kg × 10')
  expect(screen.getByRole('img', { name: /Gráfico de 2 treinos/ })).toBeInTheDocument()
})

it('exercício que não existe avisa', async () => {
  respostas['/api/academia/progresso'] = { exercicios: lista }
  abrir('/progresso/99')
  expect(await screen.findByRole('alert')).toHaveTextContent('Exercício não encontrado')
})

it('mesmo peso com mais repetições aparece como evolução na lista, no detalhe e no gráfico', async () => {
  const mesmoPeso = [5, 10].map((reps, i) => ({
    ...detalhe.treinos[i],
    series: [{ carga_kg: 40, reps }],
    melhor: { carga_kg: 40, reps },
  }))
  respostas['/api/academia/progresso'] = { exercicios: [{ ...lista[0], melhor: { carga_kg: 40, reps: 10 }, reps_na_estreia: 5 }] }
  respostas['/api/academia/progresso/5'] = { ...detalhe, treinos: mesmoPeso }
  abrir('/progresso/5')
  expect(await screen.findByText('+5 repetições com os mesmos 40 kg')).toBeInTheDocument()
  expect(screen.getByRole('link', { name: /Remada de teste/ })).toHaveTextContent('+5 repetições')
  expect(screen.queryByText('igual')).not.toBeInTheDocument()
  expect(screen.getByRole('img', { name: /Repetições com esse peso: 5, 10/ })).toBeInTheDocument()
})

it('1RM estimado usa a conta do servidor', async () => {
  const treinos = detalhe.treinos.map((t, i) => ({ ...t, um_rm_estimado_kg: [61, 72][i] }))
  respostas['/api/academia/progresso'] = { exercicios: lista }
  respostas['/api/academia/progresso/5'] = { ...detalhe, treinos }
  abrir('/progresso/5')
  fireEvent.click(await screen.findByRole('button', { name: '1RM estimado' }))
  expect(screen.getByRole('img', { name: /Último: 72 kg/ })).toBeInTheDocument()
})
