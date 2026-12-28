import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import { valoresAte, variacao, type Registro } from '../corpo/medidas'
import { Corpo } from './Corpo'

// O boneco precisa de WebGL, que o jsdom não tem: aqui ele "não abre", como num aparelho sem
// 3D. A tela tem de funcionar inteira mesmo assim.
vi.mock('../corpo/Palco', () => ({ default: () => null }))

// Medidas inventadas.
const registros: Registro[] = [
  { data: '2026-09-01', valores: { peso: 74, altura: 178, braco_d: 32, braco_e: 31.5, cintura: 82 } },
  { data: '2026-10-15', valores: { peso: 76.5, braco_d: 34.5 } },
  { data: '2026-12-05', valores: { braco_d: 37.5, braco_e: 36.8 } },
]

let resposta: Registro[]
const chamadas: { url: string; metodo: string; corpo: unknown }[] = []

beforeEach(() => {
  resposta = registros
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body ? JSON.parse(init.body as string) : undefined })
    return new Response(JSON.stringify({ registros: resposta }), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
})

const abrir = () => render(<MemoryRouter><Corpo /></MemoryRouter>)

it('valoresAte junta a última medida de cada parte; variacao compara com a anterior dela', () => {
  expect(valoresAte(registros, '2026-10-31')).toEqual({ peso: 76.5, altura: 178, braco_d: 34.5, braco_e: 31.5, cintura: 82 })
  expect(variacao(registros, 'braco_e', '2026-12-05')).toEqual({ desde: '2026-09-01', delta: 5.3 })
  expect(variacao(registros, 'cintura', '2026-12-05')).toBeNull()
})

it('mostra a evolução de uma medida e a diferença entre os lados', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('button', { name: /^Braço direito/ }))
  expect(screen.getByRole('heading', { name: 'Braço direito' })).toBeInTheDocument()
  expect(screen.getByText(/Aumentou 3 cm desde/)).toBeInTheDocument()
  expect(screen.getByText(/Diferença de 0,7 cm entre os lados/)).toBeInTheDocument()
})

it('a linha do tempo volta o corpo para um dia antigo', async () => {
  abrir()
  fireEvent.change(await screen.findByRole('slider', { name: 'Dia da medição' }), { target: { value: '0' } })
  expect(within(screen.getByRole('button', { name: /^Peso/ })).getByText('74')).toBeInTheDocument()
})

it('manda só o que foi digitado, e recusa valor impossível antes de enviar', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('button', { name: 'Registrar medidas' }))
  const braco = screen.getByRole('textbox', { name: 'Braço direito' })
  expect(braco).toHaveValue('') // a última medida é lembrete, não valor de hoje
  fireEvent.focus(braco)
  expect(screen.getByText(/dobrado e contraído/)).toBeInTheDocument()
  fireEvent.change(braco, { target: { value: '380' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar medidas' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('entre 14 e 75 cm')
  expect(chamadas.filter((c) => c.metodo === 'PUT')).toHaveLength(0)

  fireEvent.change(braco, { target: { value: '38,2' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar medidas' }))
  await waitFor(() => expect(chamadas.find((c) => c.metodo === 'PUT')?.corpo).toEqual({ valores: { braco_d: 38.2 } }))
})

it('num dia já medido, vem preenchido, e apagar o campo apaga a medida', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('button', { name: 'Registrar medidas' }))
  fireEvent.change(screen.getByLabelText('Dia da medição'), { target: { value: '2026-10-15' } })
  const peso = screen.getByRole('textbox', { name: 'Peso' })
  expect(peso).toHaveValue('76,5')
  fireEvent.change(peso, { target: { value: '' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar medidas' }))
  await waitFor(() => expect(chamadas.find((c) => c.metodo === 'PUT')).toMatchObject({ url: '/api/corpo/2026-10-15', corpo: { valores: { peso: null } } }))
})

it('sem medida nenhuma, convida a tirar as primeiras', async () => {
  resposta = []
  abrir()
  fireEvent.click(await screen.findByRole('button', { name: 'Tirar minhas medidas' }))
  expect(screen.getByRole('textbox', { name: 'Peso' })).toBeInTheDocument()
})

it('mostra proporções, o que falta para gordura estimada e o botão Antes × Depois', async () => {
  resposta = [
    { data: '2026-09-01', valores: { peso: 80, altura: 180, ombros: 120, cintura: 86, quadril: 100, coxa_d: 53, coxa_e: 51 } },
    { data: '2026-12-05', valores: { ombros: 123 } },
  ]
  abrir()
  expect(await screen.findByText('Proporções e corpo')).toBeInTheDocument()
  expect(screen.getByText('1,43')).toBeInTheDocument()
  expect(screen.getByText(/Coxas:/)).toBeInTheDocument()
  expect(screen.getByText(/Para estimar % de gordura/)).toBeInTheDocument()
  const comparar = screen.getByRole('button', { name: 'Antes × Depois' })
  expect(comparar).toHaveAttribute('aria-pressed', 'false')
  fireEvent.click(comparar)
  expect(comparar).toHaveAttribute('aria-pressed', 'true')
})

it('mostra a data mesmo com uma única medição cadastrada', async () => {
  resposta = [{ data: '2026-04-20', valores: { peso: 80, altura: 180, cintura: 88 } }]
  abrir()
  expect(await screen.findByText(/20 de abril de 2026/)).toBeInTheDocument()
})
