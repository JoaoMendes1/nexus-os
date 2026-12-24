import { fireEvent, render, screen } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { EvolucaoGeral, ItemDoProgresso, ProgressoDoExercicio } from '../progresso/tipos'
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
  { exercicio, treinos: 2, ultima_vez: '2026-12-10T12:00:00Z', melhor: { carga_kg: 45, reps: 10 }, primeira_carga_kg: 40, evolucao_pct: 12.5 },
]

const geral: EvolucaoGeral = {
  exercicios: 1,
  pontos: [{ data: '2026-12-05', pct: 0 }, { data: '2026-12-10', pct: 12.5 }],
}

const detalhe: ProgressoDoExercicio = {
  exercicio,
  treinos: [
    { sessao_id: 1, data: '2026-12-05T12:00:00Z', treino: 'Treino A', importado: true, series: [{ carga_kg: 40, reps: 10 }], melhor: { carga_kg: 40, reps: 10 }, evolucao: { pct: 0, serie: { carga_kg: 40, reps: 10 } }, recorde: null },
    {
      sessao_id: 2,
      data: '2026-12-10T12:00:00Z',
      treino: null,
      importado: false,
      series: [{ carga_kg: 45, reps: 10 }, { carga_kg: 45, reps: 8 }],
      melhor: { carga_kg: 45, reps: 10 },
      evolucao: { pct: 12.5, serie: { carga_kg: 45, reps: 10 } },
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
  respostas['/api/academia/progresso'] = { exercicios: [], geral: { exercicios: 0, pontos: [] } }
  abrir('/progresso')
  expect(await screen.findByText('Sem histórico ainda')).toBeInTheDocument()
})

it('lista os exercícios com a melhor marca por extenso e quanto subiu', async () => {
  respostas['/api/academia/progresso'] = { exercicios: lista, geral }
  abrir('/progresso')
  const link = await screen.findByRole('link', { name: /Remada de teste/ })
  expect(link).toHaveAttribute('href', '/progresso/5')
  expect(link).toHaveTextContent('Melhor: 45 kg · 10 repetições')
  expect(link).toHaveTextContent('2 treinos')
  expect(link).toHaveTextContent('+13%')
})

it('detalhe mostra recordes e histórico do mais novo para o mais antigo', async () => {
  respostas['/api/academia/progresso'] = { exercicios: lista, geral }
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
  respostas['/api/academia/progresso'] = { exercicios: lista, geral }
  abrir('/progresso/99')
  expect(await screen.findByRole('alert')).toHaveTextContent('Exercício não encontrado')
})

it('abre com a evolução geral de todos os exercícios', async () => {
  const caiu = { ...lista[0], exercicio: { ...exercicio, id: 6, nome: 'Rosca de teste' }, evolucao_pct: -4 }
  const novo = { ...lista[0], exercicio: { ...exercicio, id: 7, nome: 'Prancha de teste' }, treinos: 1, evolucao_pct: null }
  respostas['/api/academia/progresso'] = { exercicios: [...lista, caiu, novo], geral: { ...geral, exercicios: 2 } }
  abrir('/progresso')
  const cartao = await screen.findByRole('region', { name: 'Evolução geral' })
  expect(cartao).toHaveTextContent('+13%mais forte, em média, desde 05/12')
  expect(cartao).toHaveTextContent('1 subiu')
  expect(cartao).toHaveTextContent('1 caiu')
  expect(cartao).toHaveTextContent('2 exercícios feitos em pelo menos dois treinos')
  expect(screen.getByRole('link', { name: /Prancha de teste/ })).toHaveTextContent('só 1 treino')
})

it('mesmo peso com mais repetições sobe na linha de evolução', async () => {
  const treinos = [5, 10].map((reps, i) => ({
    ...detalhe.treinos[i],
    series: [{ carga_kg: 40, reps }],
    melhor: { carga_kg: 40, reps },
    evolucao: { pct: [0, 14.3][i], serie: { carga_kg: 40, reps } },
  }))
  respostas['/api/academia/progresso'] = { exercicios: lista, geral }
  respostas['/api/academia/progresso/5'] = { ...detalhe, treinos }
  abrir('/progresso/5')
  expect(await screen.findByText(/^De/)).toHaveTextContent('De 40 kg × 5 para 40 kg × 10')
  expect(screen.getByRole('img', { name: /2 treinos.*Último: \+14%, 40 kg × 10/ })).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Maior peso' }))
  expect(screen.getByRole('img', { name: /Último: 40 kg/ })).toBeInTheDocument()
})

// O aviso leva ao lugar da correção: treino já feito, treino aberto ou plano.
it('análise geral diz o que aconteceu, o que fazer e leva até lá', async () => {
  const parado = {
    exercicio_id: 5, exercicio: 'Remada de teste', metrica: '1rm_estimado', melhor: 60, ultima: 55, sessoes: 3, rir_medio: null,
    causa: 'sem_sobra', sugestao: 'Anote quanto sobrava.', de: { carga_kg: 45, reps: 10 }, para: { carga_kg: 45, reps: 7 }, caiu: true,
    sessao_id: 2, data: '2026-12-10T12:00:00Z', a_fazer: false, no_plano: true,
  }
  respostas['/api/academia/progresso'] = { exercicios: lista, geral }
  respostas['/api/academia/analise'] = {
    semana: { inicio: '2026-12-07', treinos: 2, meta: 5, series_validas: 12, volume_kg: 100, treino_aberto: true },
    volume: [{ grupo: 'Costas', series: 3, series_semana_anterior: 9, volume_kg: 100, previsto_no_plano: 9, prioridade: false }],
    platos: [parado, { ...parado, exercicio_id: 6, causa: 'no_limite', caiu: false }, { ...parado, exercicio_id: 7, a_fazer: true }],
    mapa: { inicio: '2025-12-15', fim: '2026-12-10', dias: [{ data: '2026-12-10', treinos: 1, series: 9, cardio_min: 0, descanso: false }] },
  }
  abrir('/progresso?visao=geral')
  expect(await screen.findByText('2 de 5 treinos nesta semana')).toBeInTheDocument()
  expect(screen.getByText('Em 3 treinos, foi de 45 kg × 10 para 45 kg × 7.')).toBeInTheDocument()
  expect(screen.getByRole('link', { name: /Responder agora/ })).toHaveAttribute('href', '/treino/sobra/2/5')
  expect(screen.getByRole('link', { name: /Ajustar no plano/ })).toHaveAttribute('href', '/planos?exercicio=6&ajuste=no_limite')
  expect(screen.queryByRole('link', { name: /treino de agora/ })).not.toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Ver mais 1' }))
  expect(screen.getByRole('link', { name: /treino de agora/ })).toHaveAttribute('href', '/treino?exercicio=7')
  expect(screen.getByText('1 dia desde 10 de dezembro')).toBeInTheDocument()
})
