import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Agenda as TipoAgenda, DiaDaAgenda } from '../agenda/tipos'
import { outroMes } from '../agenda/api'
import { Agenda } from './Agenda'

// Dados inventados: uma semana de dezembro de 2026 com cada estado.
function dia(data: string, parcial: Partial<DiaDaAgenda>): DiaDaAgenda {
  return { data, do_mes: true, hoje: false, estado: 'vazio', treinos: [], previsto: null, descanso: null, cardio: [], ...parcial }
}

const agenda: TipoAgenda = {
  mes: '2026-12',
  hoje: '2026-12-16',
  resumo: { feitos: 1, atividades: 1, faltas: 1, descansos: 1, previstos: 2 },
  dias: [
    dia('2026-12-07', {}),
    dia('2026-12-08', {}),
    dia('2026-12-09', {}),
    dia('2026-12-10', {}),
    dia('2026-12-11', {}),
    dia('2026-12-12', {}),
    dia('2026-12-13', { estado: 'atividade', cardio: [{ id: 5, data: '2026-12-13', tipo: 'bicicleta', minutos: 60, notas: null }] }),
    dia('2026-12-14', {
      estado: 'feito',
      treinos: [{ id: 9, treino: 'Push A', importado: false, minutos: 62, exercicios: ['Supino de teste', 'Crucifixo de teste'], series: 8 }],
    }),
    dia('2026-12-15', { estado: 'faltou' }),
    dia('2026-12-16', { estado: 'previsto', hoje: true, previsto: 'Pull B' }),
    dia('2026-12-17', { estado: 'previsto', previsto: 'Legs B' }),
    dia('2026-12-18', { estado: 'descanso', descanso: { motivo: 'Feriado de teste', automatico: false, marcado: true } }),
    dia('2026-12-19', {}),
    dia('2026-12-20', {}),
  ],
}

const chamadas: { url: string; metodo: string; corpo?: string }[] = []

beforeEach(() => {
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body as string | undefined })
    if (init?.method !== undefined && init.method !== 'GET') return new Response(null, { status: 204 })
    return new Response(JSON.stringify(agenda), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
})

function abrir() {
  render(
    <MemoryRouter>
      <Agenda />
    </MemoryRouter>,
  )
}

it('mostra o mês com feito, faltou, previsto, descanso e hoje escolhido', async () => {
  abrir()
  expect(await screen.findByText('Dezembro de 2026')).toBeInTheDocument()
  expect(screen.getByRole('gridcell', { name: /14 de dezembro: Feito, Push A/ })).toBeInTheDocument()
  expect(screen.getByRole('gridcell', { name: /15 de dezembro: Faltou/ })).toBeInTheDocument()
  expect(screen.getByRole('gridcell', { name: /18 de dezembro: Descanso, Feriado de teste/ })).toBeInTheDocument()
  const hoje = screen.getByRole('gridcell', { name: /16 de dezembro \(hoje\): Previsto, Pull B/ })
  expect(hoje).toHaveAttribute('aria-selected', 'true')
  // O detalhe abre em hoje, com o atalho para o treino do dia.
  expect(screen.getByRole('link', { name: /Ver o treino de hoje/ })).toBeInTheDocument()
})

it('tocar num dia feito mostra o resumo do treino', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /14 de dezembro/ }))
  expect(screen.getByText('Supino de teste')).toBeInTheDocument()
  expect(screen.getByText('2 exercícios · 8 séries · 62 min')).toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'Editar Push A' })).toHaveAttribute('href', '/treino/editar/9')
})

it('dia que faltou leva a registrar o treino daquele dia', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /15 de dezembro/ }))
  expect(screen.getByRole('link', { name: /registrar/ })).toHaveAttribute('href', '/treino/registrar?data=2026-12-15')
})

it('marca e tira descanso, e recarrega o mês', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /17 de dezembro/ }))
  fireEvent.change(screen.getByLabelText('Marcar como descanso'), { target: { value: ' Viagem de teste ' } })
  fireEvent.click(screen.getByRole('button', { name: 'Marcar descanso' }))
  await waitFor(() => expect(chamadas.some((c) => c.metodo === 'PUT')).toBe(true))
  const put = chamadas.find((c) => c.metodo === 'PUT')!
  expect(put.url).toBe('/api/academia/descansos/2026-12-17')
  expect(JSON.parse(put.corpo!)).toEqual({ motivo: 'Viagem de teste' })
  await waitFor(() => expect(chamadas.filter((c) => c.url.startsWith('/api/academia/agenda')).length).toBe(2))

  fireEvent.click(screen.getByRole('gridcell', { name: /18 de dezembro/ }))
  fireEvent.click(screen.getByRole('button', { name: /Tirar o descanso/ }))
  await waitFor(() => expect(chamadas.some((c) => c.metodo === 'DELETE' && c.url === '/api/academia/descansos/2026-12-18')).toBe(true))
})

it('dia só com cardio aparece como atividade, e dá para apagar', async () => {
  abrir()
  const domingo = await screen.findByRole('gridcell', { name: /13 de dezembro: Atividade, Bicicleta/ })
  fireEvent.click(domingo)
  expect(screen.getByText('1 h')).toBeInTheDocument()
  // Atividade não é falta, mas ainda dá para registrar o treino do dia.
  expect(screen.getByRole('link', { name: /registrar/ })).toHaveAttribute('href', '/treino/registrar?data=2026-12-13')
  fireEvent.pointerDown(screen.getByRole('button', { name: 'Apagar Bicicleta de 1 h' }))
  await waitFor(() => expect(chamadas.some((c) => c.metodo === 'DELETE' && c.url === '/api/academia/cardio/5')).toBe(true))
})

it('registra cardio num dia que faltou', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /15 de dezembro/ }))
  fireEvent.change(screen.getByLabelText('Tipo de atividade'), { target: { value: 'corrida' } })
  fireEvent.change(screen.getByLabelText('Duração em minutos'), { target: { value: '45' } })
  fireEvent.click(screen.getByRole('button', { name: 'Forte' }))
  fireEvent.click(screen.getByRole('button', { name: 'Registrar atividade' }))
  await waitFor(() => expect(chamadas.some((c) => c.metodo === 'POST')).toBe(true))
  const post = chamadas.find((c) => c.metodo === 'POST')!
  expect(post.url).toBe('/api/academia/cardio')
  expect(JSON.parse(post.corpo!)).toEqual({ data: '2026-12-15', tipo: 'corrida', minutos: 45, esforco: 'forte', notas: null })
})

// #39: atividade livre (ex.: abdominal) num dia que já tem treino feito.
it('registra atividade escrita num dia com treino feito', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /14 de dezembro/ }))
  expect(screen.getByText('Cardio ou outra atividade por tempo')).toBeInTheDocument()
  fireEvent.change(screen.getByLabelText('Tipo de atividade'), { target: { value: 'outro' } })
  fireEvent.change(screen.getByLabelText('Duração em minutos'), { target: { value: '15' } })
  const botao = screen.getByRole('button', { name: 'Registrar atividade' })
  // Sem escrever o que fez, não registra.
  expect(botao).toBeDisabled()
  fireEvent.change(screen.getByLabelText('O que você fez'), { target: { value: 'Abdominal' } })
  fireEvent.click(botao)
  await waitFor(() => expect(chamadas.some((c) => c.metodo === 'POST')).toBe(true))
  const post = chamadas.find((c) => c.metodo === 'POST')!
  expect(JSON.parse(post.corpo!)).toEqual({ data: '2026-12-14', tipo: 'outro', minutos: 15, esforco: null, notas: 'Abdominal' })
})

it('dia com treino feito oferece exercícios avulsos', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /14 de dezembro/ }))
  expect(screen.getByRole('link', { name: /Exercícios avulsos/ })).toHaveAttribute('href', '/treino/registrar?data=2026-12-14&avulso=1')
})

it('mostra o XP que a atividade rendeu', async () => {
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body as string | undefined })
    const corpo =
      init?.method === 'POST'
        ? { id: 8, data: '2026-12-15', tipo: 'corrida', minutos: 30, notas: null, creditos: [{ atributo: 'forca', xp: 20, motivo: 'atividade_extra' }] }
        : agenda
    return new Response(JSON.stringify(corpo), { status: init?.method === 'POST' ? 201 : 200, headers: { 'Content-Type': 'application/json' } })
  })
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /15 de dezembro/ }))
  fireEvent.change(screen.getByLabelText('Tipo de atividade'), { target: { value: 'corrida' } })
  fireEvent.change(screen.getByLabelText('Duração em minutos'), { target: { value: '30' } })
  fireEvent.click(screen.getByRole('button', { name: 'Registrar atividade' }))
  expect(await screen.findByText('+20 XP')).toBeInTheDocument()
})

it('atividade escrita aparece com o nome que a pessoa deu', async () => {
  const comAbdominal = {
    ...agenda,
    dias: agenda.dias.map((d) =>
      d.data === '2026-12-14' ? { ...d, cardio: [{ id: 7, data: '2026-12-14', tipo: 'outro' as const, minutos: 15, notas: 'abdominal' }] } : d,
    ),
  }
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, init?: RequestInit) => {
      chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body as string | undefined })
      return new Response(JSON.stringify(comAbdominal), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }),
  )
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /14 de dezembro/ }))
  expect(screen.getByRole('list', { name: 'Atividades do dia' })).toHaveTextContent('Abdominal15 min')
  expect(screen.getByRole('button', { name: 'Apagar Abdominal de 15 min' })).toBeInTheDocument()
})

it('dia futuro não oferece registrar atividade', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /17 de dezembro/ }))
  expect(screen.queryByRole('button', { name: 'Registrar atividade' })).not.toBeInTheDocument()
})

it('as setas trocam de mês', async () => {
  abrir()
  fireEvent.click(await screen.findByRole('button', { name: 'Próximo mês' }))
  await waitFor(() => expect(chamadas.some((c) => c.url === '/api/academia/agenda?mes=2027-01')).toBe(true))
})

it('outroMes atravessa a virada do ano', () => {
  expect(outroMes('2026-12', 1)).toBe('2027-01')
  expect(outroMes('2027-01', -1)).toBe('2026-12')
  expect(outroMes('2026-05', -14)).toBe('2025-03')
})

it('folga da semana aparece como descanso e ainda deixa registrar treino ou dar um motivo', async () => {
  const comFolga: TipoAgenda = {
    ...agenda,
    dias: agenda.dias.map((d) =>
      d.data === '2026-12-15'
        ? { ...d, estado: 'descanso', descanso: { motivo: null, automatico: true, marcado: false, da_semana: true } }
        : d,
    ),
  }
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(JSON.stringify(comFolga), { status: 200, headers: { 'Content-Type': 'application/json' } })),
  )
  abrir()
  fireEvent.click(await screen.findByRole('gridcell', { name: /15 de dezembro: Descanso/ }))
  expect(screen.getByText(/Descanso: folga da semana/)).toBeInTheDocument()
  expect(screen.getByRole('link', { name: /Treinei nesse dia/ })).toHaveAttribute('href', '/treino/registrar?data=2026-12-15')
  expect(screen.getByRole('button', { name: 'Marcar descanso' })).toBeInTheDocument()
})
