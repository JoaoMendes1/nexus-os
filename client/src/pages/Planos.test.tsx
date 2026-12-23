import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Plano } from '../plano/tipos'
import { Planos } from './Planos'

// Dados inventados. O fetch é falso: o teste confere o que a tela pede e o que ela mostra.
const halter = {
  id: 9,
  nome: 'Supino de teste',
  grupo: null,
  equipamento: null,
  unidade_carga: 'kg' as const,
  unidade_reps: 'reps' as const,
  incremento_kg: null,
  por_lado: true,
}

const item = (id: number, posicao: number, nome: string) => ({
  id,
  posicao,
  exercicio: { ...halter, id: id + 100, nome },
  series: 3,
  reps_min: 8,
  reps_max: 10,
  carga_kg: 52,
  descanso_s: 150,
  sugerir_progressao: true,
  notas: null,
})

const planoTeste = (): Plano[] => [
  {
    id: 1,
    nome: 'Plano de teste',
    ativo: true,
    prioridades: [],
    treinos: [
      { id: 10, nome: 'Treino A', sequencia: 1, exercicios: [item(1, 1, 'Primeiro'), item(2, 2, 'Segundo')] },
      { id: 11, nome: 'Treino B', sequencia: 2, exercicios: [] },
    ],
  },
]

let respostas: unknown[] = []
const chamadas: { url: string; metodo: string; corpo: unknown }[] = []

beforeEach(() => {
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body ? JSON.parse(String(init.body)) : undefined })
    return new Response(JSON.stringify(respostas.shift()), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
})

function abrir() {
  render(
    <MemoryRouter>
      <Planos />
    </MemoryRouter>,
  )
}

it('sem plano, manda importar em Ajustes', async () => {
  respostas = [{ planos: [], grupos: [] }]
  abrir()
  expect(await screen.findByText('Nenhum plano cadastrado')).toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'Ir para Ajustes' })).toHaveAttribute('href', '/ajustes')
})

it('lê o plano por extenso, sem botões de edição, e troca de treino', async () => {
  respostas = [{ planos: planoTeste(), grupos: ['Peito', 'Pernas'] }]
  abrir()
  expect(await screen.findByRole('heading', { name: 'Primeiro' })).toBeInTheDocument()
  expect(screen.getAllByText(/3 séries de 8 a 10 · 26 kg de cada lado \(52 kg no total\) · descanso de 2 min e meio/)).toHaveLength(2)
  expect(screen.queryByRole('button', { name: 'Subir Primeiro' })).not.toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Editar plano' }))
  expect(screen.getByRole('button', { name: 'Subir Primeiro' })).toBeDisabled()
  fireEvent.click(screen.getByRole('button', { name: /Treino B/ }))
  expect(screen.queryByRole('heading', { name: 'Primeiro' })).not.toBeInTheDocument()
})

it('editar manda o total em kg e a progressão desligada', async () => {
  respostas = [{ planos: planoTeste(), grupos: ['Peito', 'Pernas'] }, { planos: planoTeste(), grupos: ['Peito', 'Pernas'] }]
  abrir()
  await screen.findByRole('heading', { name: 'Primeiro' })
  fireEvent.click(screen.getByRole('button', { name: 'Editar plano' }))
  fireEvent.click(screen.getAllByRole('button', { name: /^Editar$/ })[0])
  fireEvent.change(screen.getByLabelText('Peso de cada lado (kg)'), { target: { value: '27,5' } })
  fireEvent.click(screen.getByRole('checkbox'))
  fireEvent.click(screen.getByRole('button', { name: 'Salvar' }))
  await waitFor(() => expect(chamadas).toHaveLength(2))
  expect(chamadas[1]).toEqual({
    url: '/api/academia/plano-exercicios/1',
    metodo: 'PUT',
    corpo: { series: 3, reps_min: 8, reps_max: 10, carga_kg: 55, descanso_s: 150, sugerir_progressao: false, notas: null },
  })
})

it('faixa invertida é barrada antes de ir ao servidor', async () => {
  respostas = [{ planos: planoTeste(), grupos: ['Peito', 'Pernas'] }]
  abrir()
  await screen.findByRole('heading', { name: 'Primeiro' })
  fireEvent.click(screen.getByRole('button', { name: 'Editar plano' }))
  fireEvent.click(screen.getAllByRole('button', { name: /^Editar$/ })[0])
  fireEvent.change(screen.getByLabelText('Repetições (máx.)'), { target: { value: '5' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Repetições')
  expect(chamadas).toHaveLength(1)
})

it('remover pede para segurar o botão', async () => {
  respostas = [{ planos: planoTeste(), grupos: ['Peito', 'Pernas'] }, { planos: planoTeste(), grupos: ['Peito', 'Pernas'] }]
  abrir()
  await screen.findByRole('heading', { name: 'Primeiro' })
  fireEvent.click(screen.getByRole('button', { name: 'Editar plano' }))
  // Um toque rápido não apaga: só segurar (nos testes, sem animação, encher é instantâneo).
  fireEvent.click(screen.getByRole('button', { name: 'Remover Segundo' }))
  expect(chamadas).toHaveLength(1)
  fireEvent.pointerDown(screen.getByRole('button', { name: 'Remover Segundo' }))
  await waitFor(() => expect(chamadas[1]).toEqual({ url: '/api/academia/plano-exercicios/2', metodo: 'DELETE', corpo: undefined }))
})

it('tocar num grupo liga a prioridade do plano', async () => {
  const comPrioridade = planoTeste()
  comPrioridade[0].prioridades = ['Pernas']
  respostas = [{ planos: planoTeste(), grupos: ['Peito', 'Pernas'] }, { planos: comPrioridade, grupos: ['Peito', 'Pernas'] }]
  abrir()
  fireEvent.click(await screen.findByRole('button', { name: 'Pernas' }))
  await waitFor(() => expect(chamadas[1]).toEqual({ url: '/api/academia/planos/1/prioridades', metodo: 'PUT', corpo: { grupos: ['Pernas'] } }))
  expect(await screen.findByRole('button', { name: 'Pernas', pressed: true })).toBeInTheDocument()
})

it('vindo do Progresso, abre editando o exercício certo, com o que mudar', async () => {
  respostas = [{ planos: planoTeste(), grupos: [] }]
  render(
    <MemoryRouter initialEntries={['/planos?exercicio=102&ajuste=no_limite']}>
      <Planos />
    </MemoryRouter>,
  )
  expect(await screen.findByRole('region', { name: 'O que mudar' })).toHaveTextContent('Em Séries, tire 1.')
  expect(screen.getByRole('textbox', { name: 'Séries' }).closest('li')).toHaveTextContent('Segundo')
})
