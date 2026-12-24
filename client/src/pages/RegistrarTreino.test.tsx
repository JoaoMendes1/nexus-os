import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router'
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
const abdominal = { ...base, id: 9, nome: 'Abdominal de teste', grupo: 'Abdômen', unidade_carga: 'peso_corporal' as const, por_lado: false }
const treino = { id: 3, nome: 'Legs A', plano: 'Plano de teste' }
const estado: Estado = { sessao: null, proximo: treino, recomendacao: null, semana: [], treinos: [treino] }

let enviado: unknown = null

beforeEach(() => {
  enviado = null
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    let corpo: unknown = estado
    if (url.startsWith('/api/academia/treinos-feitos/modelo')) corpo = { exercicios: modelo }
    if (url === '/api/academia/exercicios') corpo = { exercicios: [abdominal] }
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

it('edita um treino já registrado: vem preenchido, guarda o RIR que já existia e salva com PUT', async () => {
  const gravado = {
    sessao_id: 42,
    data: '2026-12-09',
    treino_id: 3,
    treino: 'Legs A',
    importado: false,
    notas: 'nota de teste',
    exercicios: [
      { exercicio: agachamento, notas: null, series: [1, 2, 3].map((n) => ({ numero: n, carga_kg: 60, reps: 10, rir: null })) },
      {
        exercicio: legPress,
        notas: null,
        series: [
          { numero: 1, carga_kg: 180, reps: 12, rir: 2 },
          { numero: 2, carga_kg: 180, reps: 10, rir: null, aquecimento: true },
        ],
      },
    ],
  }
  let metodo = ''
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    let corpo: unknown = estado
    if (url === '/api/academia/treinos-feitos/42') {
      if (init?.method === 'PUT') {
        metodo = 'PUT'
        enviado = JSON.parse(String(init.body))
        corpo = { sessao_id: 42, data: '2026-12-09', series: 5 }
      } else corpo = gravado
    }
    if (url.startsWith('/api/academia/treinos-feitos/modelo')) throw new Error('a edição não carrega o modelo')
    return new Response(JSON.stringify(corpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
  render(
    <MemoryRouter initialEntries={['/treino/editar/42']}>
      <Routes>
        <Route path="/treino/editar/:sessao" element={<RegistrarTreino />} />
      </Routes>
    </MemoryRouter>,
  )
  expect(await screen.findByRole('heading', { name: 'Editar treino' })).toBeInTheDocument()
  expect(await screen.findByText('Agachamento de teste')).toBeInTheDocument()
  expect(screen.getByLabelText('Outro dia')).toHaveValue('2026-12-09')
  expect(screen.getByLabelText('Observações')).toHaveValue('nota de teste')
  // Séries iguais: "3 × 10 com 60"; o leg press, com séries diferentes, vem série por série.
  expect(screen.getByRole('textbox', { name: 'Séries' })).toHaveValue('3')
  expect(screen.getAllByRole('textbox', { name: 'Kg de cada lado' })[0]).toHaveValue('90')

  fireEvent.change(screen.getAllByRole('textbox', { name: 'Peso (kg)' })[0], { target: { value: '62,5' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar alterações' }))

  expect(await screen.findByText('5 séries gravadas')).toBeInTheDocument()
  expect(metodo).toBe('PUT')
  const pedido = enviado as { data: string; treino_id: number; exercicios: { series: unknown[] }[] }
  expect(pedido.data).toBe('2026-12-09')
  expect(pedido.treino_id).toBe(3)
  expect(pedido.exercicios[0].series).toEqual(Array(3).fill({ carga_kg: 62.5, reps: 10 }))
  expect(pedido.exercicios[1].series).toEqual([
    { carga_kg: 180, reps: 12, rir: 2 },
    { carga_kg: 180, reps: 10, aquecimento: true },
  ])
})

// #39: abdominal feito de manhã num dia que já tem treino. Sem treino do plano, só o que foi escolhido.
it('exercícios avulsos: sem treino do plano, escolhendo do catálogo', async () => {
  render(
    <MemoryRouter initialEntries={['/treino/registrar?data=2026-12-10&avulso=1']}>
      <RegistrarTreino />
    </MemoryRouter>,
  )
  expect(screen.getByRole('heading', { name: 'Exercícios avulsos' })).toBeInTheDocument()
  fireEvent.click(await screen.findByRole('button', { name: /Abdominal de teste/ }))
  expect(screen.queryByRole('button', { name: 'Legs A' })).not.toBeInTheDocument()
  expect(screen.queryByText('Agachamento de teste')).not.toBeInTheDocument()
  fireEvent.change(screen.getByRole('textbox', { name: 'Séries' }), { target: { value: '3' } })
  fireEvent.change(screen.getByRole('textbox', { name: 'Repetições' }), { target: { value: '20' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar exercícios' }))
  expect(await screen.findByText('7 séries registradas')).toBeInTheDocument()
  const pedido = enviado as { treino_id: number | null; data: string; exercicios: { exercicio_id: number; series: { carga_kg: number | null; reps: number }[] }[] }
  expect(pedido.treino_id).toBeNull()
  expect(pedido.data).toBe('2026-12-10')
  expect(pedido.exercicios).toEqual([{ exercicio_id: 9, series: Array(3).fill({ carga_kg: null, reps: 20 }) }])
})
