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
  respostas = [{ planos: [] }]
  abrir()
  expect(await screen.findByText('Nenhum plano cadastrado')).toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'Ir para Ajustes' })).toHaveAttribute('href', '/ajustes')
})

it('mostra o alvo com a carga por lado e troca de treino', async () => {
  respostas = [{ planos: planoTeste() }]
  abrir()
  expect(await screen.findByRole('heading', { name: 'Primeiro' })).toBeInTheDocument()
  expect(screen.getAllByText(/26 kg por lado \(52 kg\)/)).toHaveLength(2)
  expect(screen.getByRole('button', { name: 'Subir Primeiro' })).toBeDisabled()
  fireEvent.click(screen.getByRole('button', { name: 'Treino B' }))
  expect(screen.queryByRole('heading', { name: 'Primeiro' })).not.toBeInTheDocument()
})

it('editar manda o total em kg e a progressão desligada', async () => {
  respostas = [{ planos: planoTeste() }, { planos: planoTeste() }]
  abrir()
  await screen.findByRole('heading', { name: 'Primeiro' })
  fireEvent.click(screen.getAllByRole('button', { name: /Editar/ })[0])
  fireEvent.change(screen.getByLabelText('Carga por lado (kg)'), { target: { value: '27,5' } })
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
  respostas = [{ planos: planoTeste() }]
  abrir()
  await screen.findByRole('heading', { name: 'Primeiro' })
  fireEvent.click(screen.getAllByRole('button', { name: /Editar/ })[0])
  fireEvent.change(screen.getByLabelText('Reps máx.'), { target: { value: '5' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Reps')
  expect(chamadas).toHaveLength(1)
})

it('remover pede confirmação', async () => {
  respostas = [{ planos: planoTeste() }, { planos: planoTeste() }]
  abrir()
  await screen.findByRole('heading', { name: 'Primeiro' })
  fireEvent.click(screen.getByRole('button', { name: 'Remover Segundo' }))
  expect(chamadas).toHaveLength(1)
  fireEvent.click(screen.getByRole('button', { name: 'Remover do plano' }))
  await waitFor(() => expect(chamadas[1]).toEqual({ url: '/api/academia/plano-exercicios/2', metodo: 'DELETE', corpo: undefined }))
})
