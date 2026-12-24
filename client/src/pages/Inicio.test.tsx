import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Estado } from '../academia/tipos'
import type { Treinador } from '../treinador/tipos'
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

const treinador: Treinador = {
  titulo: 'Você não treinou sábado e domingo',
  texto: 'O que aconteceu?',
  perguntar: ['2026-12-19', '2026-12-20'],
  semana: {
    meta: 5,
    feitos: 0,
    folgas: 1,
    situacao: 'com_folga',
    frase: 'Faltam 5 treinos e restam 6 dias: dá para folgar 1.',
    lembrete: '',
    escolhidos: 0,
    adaptada: false,
    sugestao: { dias: 3, porque: 'Com 3 treinos nesta semana, seguir a ordem do plano deixa pernas sem treino.' },
    dias: [
      { data: '2026-12-21', hoje: false, estado: 'faltou', treino: null, feriado: null, marcado: false },
      { data: '2026-12-22', hoje: true, estado: 'treino', treino: 'Legs A', feriado: null, marcado: false },
      { data: '2026-12-25', hoje: false, estado: 'treino', treino: 'Pull A', feriado: 'Natal', marcado: false },
    ],
  },
  pausas: [],
  hoje: { nivel: 'normal', titulo: 'Hoje: treino normal', porque: '' },
  amanha: null,
  checkin: null,
  marcadas: [],
  confirmar: [],
  cuidado: '',
}

const chamadas: { url: string; metodo: string; corpo?: unknown }[] = []

beforeEach(() => {
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body ? JSON.parse(init.body as string) : undefined })
    if (url === '/api/academia/treinador') return Response.json(treinador)
    if (url.startsWith('/api/academia/treinador/')) return Response.json({ ...treinador, titulo: 'Combinado', perguntar: [] })
    if (url === '/api/academia/checkin' || url === '/api/academia/semana' || url.startsWith('/api/academia/atividades-marcadas')) return Response.json(treinador)
    if (url.startsWith('/api/academia/descansos/')) return new Response(null, { status: 204 })
    if (url === '/api/academia/exercicios') return Response.json({ exercicios: [exercicio] })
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

it('pergunta pelas faltas, manda o motivo e recarrega o treino do dia', async () => {
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  expect(await screen.findByText('Você não treinou sábado e domingo')).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Sem tempo' }))
  expect(await screen.findByText('Combinado')).toBeInTheDocument()
  expect(screen.queryByRole('button', { name: 'Sem tempo' })).toBeNull()
  expect(chamadas).toContainEqual({ url: '/api/academia/treinador/resposta', metodo: 'POST', corpo: { motivo: 'sem_tempo' } })
  await waitFor(() => expect(chamadas.filter((c) => c.url === '/api/academia/treino-atual')).toHaveLength(2))
})

it('dor pergunta o que é, onde, os sinais de alerta e por quantos dias antes de mandar', async () => {
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: 'Dor' }))
  fireEvent.click(screen.getByRole('button', { name: /Dor que incomoda/ }))
  fireEvent.click(await screen.findByRole('button', { name: 'Pernas' }))
  fireEvent.click(screen.getByRole('button', { name: 'Nenhum' }))
  fireEvent.click(screen.getByRole('button', { name: '7 dias' }))
  expect(await screen.findByText('Combinado')).toBeInTheDocument()
  expect(chamadas).toContainEqual({ url: '/api/academia/treinador/resposta', metodo: 'POST', corpo: { motivo: 'dor', grupo: 'Pernas', tipo: 'dor', dias: 7 } })
})

it('tocar num dia previsto marca folga nele', async () => {
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: /sexta-feira, Natal, treino previsto, Pull A/ }))
  await waitFor(() => expect(chamadas).toContainEqual({ url: '/api/academia/descansos/2026-12-25', metodo: 'PUT', corpo: { motivo: 'Folga' } }))
})

it('com pouco tempo, mostra e começa só a versão curta', async () => {
  const rec = estado.recomendacao!
  const extra = { ...rec.exercicios[0], exercicio: { ...exercicio, id: 8, nome: 'Extensora de teste' }, na_curta: false }
  estado.recomendacao = { ...rec, minutos_curta: 35, exercicios: [{ ...rec.exercicios[0], na_curta: true }, extra] }
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  expect(await screen.findByText('Extensora de teste')).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: /pouco tempo/ }))
  expect(screen.queryByText('Extensora de teste')).toBeNull()
  fireEvent.click(screen.getAllByRole('button', { name: /Começar/ })[0])
  await waitFor(() => expect(chamadas).toContainEqual({ url: '/api/academia/sessoes', metodo: 'POST', corpo: { treino_id: 3, curto: true, sem_reposicao: false, leve: false, sem_enxugar: false } }))
  estado.recomendacao = rec
})

it('conta como acordou, uma lesão com sinal de alerta e um jogo de toda semana', async () => {
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: 'Como acordei' }))
  fireEvent.click(screen.getByRole('button', { name: 'Mal' }))
  expect(screen.getByRole('button', { name: 'Salvar' })).toBeDisabled()
  fireEvent.click(screen.getByRole('button', { name: 'Baixa' }))
  fireEvent.click(screen.getByRole('button', { name: 'Salvar' }))
  await waitFor(() => expect(chamadas).toContainEqual({ url: '/api/academia/checkin', metodo: 'PUT', corpo: { sono: 1, disposicao: 1 } }))

  fireEvent.click(screen.getByRole('button', { name: 'Dor ou lesão' }))
  fireEvent.click(screen.getByRole('button', { name: /Lesão leve/ }))
  fireEvent.click(screen.getByRole('button', { name: 'Joelho' }))
  fireEvent.click(screen.getByRole('button', { name: 'Sim, tenho' }))
  await waitFor(() =>
    expect(chamadas).toContainEqual({ url: '/api/academia/treinador/pausas', metodo: 'PUT', corpo: { grupo: 'Joelho', tipo: 'lesao_leve', alerta: true } }),
  )

  fireEvent.click(await screen.findByRole('button', { name: 'Vou jogar' }))
  fireEvent.change(screen.getByLabelText('Quando'), { target: { value: '3' } })
  fireEvent.click(screen.getByRole('button', { name: 'Forte' }))
  fireEvent.click(screen.getByRole('button', { name: 'Marcar' }))
  await waitFor(() =>
    expect(chamadas).toContainEqual({
      url: '/api/academia/atividades-marcadas',
      metodo: 'POST',
      corpo: { tipo: 'futebol', minutos: 60, esforco: 'forte', dia_da_semana: 3 },
    }),
  )
})

it('em dia leve, já mostra menos séries e sem subir o peso; dá para fazer completo', async () => {
  const rec = estado.recomendacao!
  estado.recomendacao = {
    ...rec,
    exercicios: [{ ...rec.exercicios[0], series_leves: 3 }],
    prontidao: { nivel: 'leve', titulo: 'Hoje: treino leve', porque: 'Ontem foi puxado (treino e futebol).' },
  }
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  expect(await screen.findByText(/3 séries de 8 a 10/)).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: /Fazer completo/ }))
  expect(screen.getByText(/4 séries de 8 a 10/)).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Quero mais leve' }))
  fireEvent.click(screen.getAllByRole('button', { name: /Começar/ })[0])
  await waitFor(() =>
    expect(chamadas).toContainEqual({ url: '/api/academia/sessoes', metodo: 'POST', corpo: { treino_id: 3, curto: false, sem_reposicao: false, leve: true, sem_enxugar: false } }),
  )
  estado.recomendacao = rec
})

it('aceita a semana sugerida e escolhe outro número de treinos', async () => {
  render(
    <MemoryRouter>
      <Inicio />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: 'Montar semana de 3 treinos' }))
  await waitFor(() => expect(chamadas).toContainEqual({ url: '/api/academia/semana', metodo: 'PUT', corpo: { dias: 3 } }))
  fireEvent.click(screen.getByRole('button', { name: /Mudar o número de treinos/ }))
  fireEvent.click(screen.getByRole('button', { name: '4 treinos' }))
  await waitFor(() => expect(chamadas).toContainEqual({ url: '/api/academia/semana', metodo: 'PUT', corpo: { dias: 4 } }))
})
