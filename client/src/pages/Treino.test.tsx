import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Estado, Serie } from '../academia/tipos'
import { Treino } from './Treino'

// Dados inventados. O fetch é falso: o teste confere o que a tela pede e o que ela mostra.

const exercicio = {
  id: 7,
  nome: 'Leg press de teste',
  grupo: null,
  equipamento: null,
  unidade_carga: 'kg' as const,
  unidade_reps: 'reps' as const,
  incremento_kg: 5,
  por_lado: true,
}

const treinoA = { id: 1, nome: 'Treino A', plano: 'Plano de teste' }
const alvoA = { series: 3, reps_min: 10, reps_max: 12, carga_kg: 120, descanso_s: 120, notas: null }
const semTreino: Estado = {
  sessao: null,
  proximo: treinoA,
  recomendacao: {
    treino: treinoA,
    motivo: 'Faz 5 dias que você não treina pernas.',
    grupos: ['Pernas'],
    exercicios: [{ exercicio, alvo: alvoA, ultima_vez: null, progressao: null }],
  },
  semana: [],
  treinos: [treinoA],
}

const comTreino = (series: Serie[]): Estado => ({
  ...semTreino,
  sessao: {
    id: 3,
    iniciada_em: '2026-12-15T18:00:00Z',
    treino: 'Treino A',
    exercicios: [
      {
        id: 11,
        posicao: 1,
        exercicio,
        substituiu: null,
        alvo: alvoA,
        series,
        ultima_vez: { data: '2026-12-08T18:00:00Z', series: [{ numero: 1, carga_kg: 110, reps: 12, rir: null }] },
        progressao: null,
      },
    ],
  },
})

let respostas: Estado[] = []
const chamadas: { url: string; metodo: string; corpo: unknown }[] = []

beforeEach(() => {
  localStorage.clear()
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body ? JSON.parse(String(init.body)) : undefined })
    const corpo = respostas.shift()
    return new Response(JSON.stringify(corpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
})

it('sem treino aberto, mostra o recomendado com o porquê e começa por ele', async () => {
  respostas = [semTreino, comTreino([])]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  expect(await screen.findByText('Faz 5 dias que você não treina pernas.')).toBeInTheDocument()
  expect(screen.getByText(/3 séries de 10 a 12 · 60 kg de cada lado \(120 kg no total\)/)).toBeInTheDocument()
  fireEvent.click((await screen.findAllByRole('button', { name: /Começar treino de pernas/ }))[0])

  await screen.findByRole('heading', { name: 'Leg press de teste' })
  expect(chamadas[1]).toEqual({ url: '/api/academia/sessoes', metodo: 'POST', corpo: { treino_id: 1, curto: false, sem_reposicao: false, leve: false, sem_enxugar: false } })
  // Alvo com carga por lado, e a última vez.
  expect(screen.getAllByText(/60 kg de cada lado \(120 kg no total\)/).length).toBeGreaterThan(0)
  expect(screen.getAllByText('55 kg × 12').length).toBeGreaterThan(0)
})

it('registrar série manda o total em kg e liga o descanso do plano', async () => {
  respostas = [comTreino([]), comTreino([{ id: 50, numero: 1, carga_kg: 125, reps: 11, rir: 2 }])]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  await screen.findByRole('heading', { name: 'Leg press de teste' })

  // Sugestão: carga do plano, por lado (60). Sobe um passo (5) e informa as reps.
  const carga = screen.getByLabelText('Peso de cada lado (kg)') as HTMLInputElement
  expect(carga.value).toBe('60')
  fireEvent.change(carga, { target: { value: '62,5' } })
  fireEvent.change(screen.getByLabelText('Repetições'), { target: { value: '11' } })
  fireEvent.click(screen.getByRole('button', { name: /quantas repetições ainda sobravam/ }))
  fireEvent.click(screen.getByRole('button', { name: '2' }))
  fireEvent.click(screen.getByRole('button', { name: 'Salvar série 1' }))

  await waitFor(() => expect(chamadas).toHaveLength(2))
  expect(chamadas[1]).toEqual({
    url: '/api/academia/sessoes/3/series',
    metodo: 'POST',
    corpo: { sessao_exercicio_id: 11, carga_kg: 125, reps: 11, rir: 2 },
  })
  expect((await screen.findAllByRole('timer', { name: 'Descanso' }))[0]).toHaveTextContent('2:00')
  // O formulário recomeça na série 2, repetindo a última.
  expect(screen.getByRole('button', { name: 'Salvar série 2' })).toBeInTheDocument()
  expect((screen.getByLabelText('Repetições') as HTMLInputElement).value).toBe('11')
})

it('treino sem série se cancela num toque', async () => {
  respostas = [comTreino([]), semTreino]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: 'Cancelar treino' }))
  await waitFor(() => expect(chamadas[1]).toEqual({ url: '/api/academia/sessoes/3', metodo: 'DELETE', corpo: undefined }))
  expect((await screen.findAllByRole('button', { name: /Começar treino de pernas/ })).length).toBeGreaterThan(0)
})

it('com série, o atalho de cancelar some', async () => {
  respostas = [comTreino([{ id: 50, numero: 1, carga_kg: 125, reps: 11, rir: null }])]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  await screen.findByRole('heading', { name: 'Leg press de teste' })
  expect(screen.queryByRole('button', { name: 'Cancelar treino' })).not.toBeInTheDocument()
})

it('progressão dupla sugere a carga nova e diz por quê', async () => {
  const estado = comTreino([])
  estado.sessao!.exercicios[0].progressao = { acao: 'subir', carga_anterior_kg: 120, carga_kg: 125, reps_alvo: 10 }
  respostas = [estado]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  await screen.findByRole('heading', { name: 'Leg press de teste' })
  expect((screen.getByLabelText('Peso de cada lado (kg)') as HTMLInputElement).value).toBe('62,5')
  expect(screen.getAllByText(/você fez o máximo em todas as séries/).length).toBeGreaterThan(0)
  expect(screen.getAllByText('62,5 kg de cada lado (125 kg no total)').length).toBeGreaterThan(0)
})

it('depois de concluir, mostra o XP e os recordes do treino', async () => {
  const concluido: Estado = {
    ...semTreino,
    concluido: {
      creditos: [
        { atributo: 'forca', xp: 100, motivo: 'treino_concluido' },
        { atributo: 'forca', xp: 50, motivo: 'recorde_pessoal' },
      ],
      recordes: [{ exercicio_id: 7, exercicio: 'Leg press de teste', carga_kg: 125, reps: 11, tipo: 'carga' }],
    },
  }
  respostas = [comTreino([{ id: 50, numero: 1, carga_kg: 125, reps: 11, rir: null }]), concluido]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  fireEvent.click((await screen.findAllByRole('button', { name: /Terminar treino/ }))[0])
  fireEvent.click(screen.getByRole('button', { name: 'Concluir' }))
  const resumo = await screen.findByRole('status', { name: 'Treino concluído' })
  expect(resumo).toHaveTextContent('+150')
  expect(resumo).toHaveTextContent('Recorde pessoal +50')
  expect(resumo).toHaveTextContent('Leg press de teste125 kg × 11')
})

it('segundo treino do dia: diz que não rende XP', async () => {
  respostas = [comTreino([{ id: 50, numero: 1, carga_kg: 125, reps: 11, rir: null }]), { ...semTreino, concluido: { creditos: [], recordes: [] } }]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  fireEvent.click((await screen.findAllByRole('button', { name: /Terminar treino/ }))[0])
  fireEvent.click(screen.getByRole('button', { name: 'Concluir' }))
  expect(await screen.findByRole('status', { name: 'Treino concluído' })).toHaveTextContent('sem XP')
})

it('sem histórico, diz que o peso é meta do plano, mostra o parecido e troca por ele', async () => {
  const estado = comTreino([])
  const item = estado.sessao!.exercicios[0]
  item.ultima_vez = null
  item.parecido = {
    exercicio: { ...exercicio, id: 8, nome: 'Leg press articulado de teste' },
    ultima_vez: { data: '2026-12-08T18:00:00Z', series: [{ numero: 1, carga_kg: 100, reps: 12, rir: null }] },
  }
  const trocado = comTreino([])
  Object.assign(trocado.sessao!.exercicios[0], { exercicio: item.parecido.exercicio, alvo: { ...alvoA, carga_kg: null }, ultima_vez: item.parecido.ultima_vez })
  respostas = [estado, trocado]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  expect(await screen.findByText(/ainda não anotou peso neste exercício/)).toBeInTheDocument()
  expect(screen.getByText(/· meta do plano/)).toBeInTheDocument()
  expect(screen.getByText(/50 kg × 12/)).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: /Vou fazer esse/ }))
  await screen.findByRole('heading', { name: 'Leg press articulado de teste' })
  expect(chamadas[1]).toMatchObject({ url: '/api/academia/sessoes/3/exercicios/11/trocar', metodo: 'POST' })
  // O formulário recomeça com o peso do exercício novo, não com a meta do antigo.
  expect((screen.getByLabelText('Peso de cada lado (kg)') as HTMLInputElement).value).toBe('50')
  expect(screen.queryByText(/ainda não anotou peso/)).not.toBeInTheDocument()
})

it('subir sem saber o próximo peso parte do que foi feito, não da meta do plano', async () => {
  const estado = comTreino([])
  estado.sessao!.exercicios[0].progressao = { acao: 'subir', carga_anterior_kg: 140, carga_kg: null, reps_alvo: 10 }
  respostas = [estado]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  await screen.findByRole('heading', { name: 'Leg press de teste' })
  expect((screen.getByLabelText('Peso de cada lado (kg)') as HTMLInputElement).value).toBe('70')
  expect(screen.getByText(/mais de/)).toBeInTheDocument()
})

// Dois exercícios, para conferir para onde a tela vai depois de pular.
function comDois(pulado: string | null, parecido = false): Estado {
  const base = comTreino([])
  const [leg] = base.sessao!.exercicios
  const cadeira = { ...exercicio, id: 8, nome: 'Cadeira de teste', por_lado: false }
  return {
    ...base,
    sessao: {
      ...base.sessao!,
      exercicios: [
        { ...leg, pulado, ...(parecido ? { ultima_vez: null, parecido: { exercicio: cadeira, ultima_vez: { data: '2026-12-08T18:00:00Z', series: [{ numero: 1, carga_kg: 66, reps: 12, rir: null }] } } } : {}) },
        { ...leg, id: 12, posicao: 2, exercicio: { ...cadeira, id: 9, nome: 'Flexora de teste' } },
      ],
    },
  }
}

it('pular pede o motivo, vai para o próximo e dá para desfazer', async () => {
  respostas = [comDois(null), comDois('A academia vai fechar'), comDois(null)]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: 'Pular este exercício' }))
  fireEvent.click(screen.getByRole('button', { name: 'A academia vai fechar' }))
  await screen.findByRole('heading', { name: 'Flexora de teste' })
  expect(chamadas[1]).toEqual({ url: '/api/academia/sessoes/3/exercicios/11/pulo', metodo: 'PUT', corpo: { motivo: 'A academia vai fechar' } })

  fireEvent.click(screen.getAllByRole('button', { name: /Leg press de teste/ })[0])
  expect(await screen.findByText('Pulado')).toBeInTheDocument()
  expect(screen.queryByRole('button', { name: /Salvar série/ })).not.toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Vou fazer' }))
  await screen.findByRole('button', { name: 'Salvar série 1' })
  expect(chamadas[2]).toMatchObject({ url: '/api/academia/sessoes/3/exercicios/11/pulo', metodo: 'DELETE' })
})

it('juntar passa o parecido para o nome que fica, segurando para confirmar', async () => {
  const semMeta = (e: Estado): Estado => ({
    ...e,
    sessao: { ...e.sessao!, exercicios: e.sessao!.exercicios.map((x) => ({ ...x, alvo: { ...alvoA, carga_kg: null } })) },
  })
  respostas = [semMeta(comDois(null, true)), semMeta(comDois(null))]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: 'É o mesmo aparelho: juntar' }))
  // O nome do treino já vem escolhido para ficar.
  expect(screen.getByRole('radio', { name: 'Leg press de teste' })).toBeChecked()
  fireEvent.pointerDown(screen.getByRole('button', { name: 'Juntar em Leg press de teste' }))
  await waitFor(() => expect(chamadas).toHaveLength(2))
  expect(chamadas[1]).toEqual({ url: '/api/academia/exercicios/8/juntar', metodo: 'POST', corpo: { fica_id: 7 } })
  // O peso que veio junto já aparece preenchido: 110 kg no total são 55 de cada lado.
  await waitFor(() => expect(screen.getByLabelText('Peso de cada lado (kg)')).toHaveValue('55'))
})

it('mostra o que ficou faltando, quando volta e deixa começar sem a reposição', async () => {
  const rosca = { ...exercicio, id: 8, nome: 'Rosca de teste', por_lado: false }
  const falta = { grupo: 'Bíceps', treino: 'Treino B', data: '2026-12-14', series_do_plano: 3, series_que_faltaram: 3 }
  respostas = [
    {
      ...semTreino,
      recomendacao: {
        ...semTreino.recomendacao!,
        exercicios: [
          ...semTreino.recomendacao!.exercicios,
          { exercicio: rosca, alvo: { ...alvoA, series: 2 }, ultima_vez: null, progressao: null, repor: { treino: 'Treino B', data: '2026-12-14' } },
        ],
      },
      reposicao: {
        frase: '1 volta nesta semana.',
        exercicios: [
          { ...falta, exercicio_id: 9, nome: 'Remada de teste', destino: 'coberto', porque: 'Não faz falta.', em: null },
          { ...falta, exercicio_id: 8, nome: 'Rosca de teste', destino: 'repor', porque: 'É prioridade sua.', em: { data: '2026-01-01', treino: 'Treino A', series: 2 } },
        ],
      },
    },
    comTreino([]),
  ]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  const cartao = await screen.findByRole('region', { name: 'O que ficou faltando' })
  const linhas = [...cartao.querySelectorAll('li')].map((l) => l.textContent)
  expect(linhas[0]).toContain('Rosca de teste2 séries na quinta, junto com o Treino A')
  expect(linhas[1]).toContain('Remada de teste')
  expect(screen.getByText('Faltou no Treino B')).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Hoje não' }))
  expect(screen.queryByText('Faltou no Treino B')).not.toBeInTheDocument()
  fireEvent.click(screen.getAllByRole('button', { name: /Começar/ })[0])
  await waitFor(() => expect(chamadas.at(-1)?.corpo).toEqual({ treino_id: 1, curto: false, sem_reposicao: true, leve: false, sem_enxugar: false }))
})

it('com o treino de hoje feito, mostra o resultado e o próximo dia, sem mandar treinar de novo', async () => {
  const amanha = new Date()
  amanha.setDate(amanha.getDate() + 1)
  const data = `${amanha.getFullYear()}-${String(amanha.getMonth() + 1).padStart(2, '0')}-${String(amanha.getDate()).padStart(2, '0')}`
  respostas = [
    {
      ...semTreino,
      recomendacao: { ...semTreino.recomendacao!, data, motivo: 'Até lá, 2 dias de descanso para pernas.' },
      feito: { treinos: ['Treino B'], grupos: ['Costas'], minutos: 100, series: 24, creditos: [{ atributo: 'forca', xp: 100, motivo: 'treino_concluido' }], recordes: [] },
    },
    comTreino([]),
  ]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  const resultado = await screen.findByRole('region', { name: 'Treino concluído' })
  expect(resultado).toHaveTextContent('Treino de costas feito')
  expect(resultado).toHaveTextContent('1h40')
  const proximo = screen.getByRole('region', { name: 'Próximo treino' })
  expect(proximo).toHaveTextContent('amanhãTreino de pernas')
  expect(screen.queryByText('O que fazer hoje')).not.toBeInTheDocument()
  expect(screen.queryByRole('button', { name: /Começar/ })).not.toBeInTheDocument()
  // Quem quiser treinar outra vez ainda consegue.
  fireEvent.click(screen.getByRole('button', { name: 'Treinar de novo hoje' }))
  fireEvent.click(screen.getByRole('button', { name: 'Treino A' }))
  await waitFor(() => expect(chamadas.at(-1)).toMatchObject({ metodo: 'POST', corpo: { treino_id: 1 } }))
})

// O mesmo treino, com a observação de hoje e o lembrete de outro dia.
function comObservacao(observacao: string | null): Estado {
  const e = comTreino([{ id: 50, numero: 1, carga_kg: 125, reps: 11, rir: null }])
  Object.assign(e.sessao!.exercicios[0], {
    observacao,
    memorias: [
      { id: 2, tipo: 'regulagem', titulo: 'Regulagem', texto: 'Banco no furo 4', data: '2026-12-10' },
      { id: 1, tipo: 'exercicio', titulo: 'Leg press', texto: 'Joelho estalou', data: '2026-12-08' },
    ],
  })
  return e
}

it('anota a observação do exercício e mostra a de outro dia como lembrete', async () => {
  respostas = [comObservacao(null), comObservacao('Pés mais altos')]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  expect(await screen.findByText('Joelho estalou')).toBeInTheDocument()
  expect(screen.queryByText('Banco no furo 4')).not.toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Anotar observação' }))
  fireEvent.change(screen.getByLabelText('Observação deste exercício'), { target: { value: ' Pés mais altos ' } })
  fireEvent.click(screen.getByRole('button', { name: 'Salvar' }))
  expect(await screen.findByText('Sua observação de hoje')).toBeInTheDocument()
  expect(chamadas[1]).toEqual({ url: '/api/academia/sessoes/3/exercicios/11/observacao', metodo: 'PUT', corpo: { observacao: 'Pés mais altos' } })
  expect(localStorage.length).toBe(0)
})

it('observação sem salvar volta ao abrir a tela e entra antes de concluir', async () => {
  localStorage.setItem('nexus.observacao.11', 'Doeu o joelho')
  respostas = [comObservacao(null), comObservacao('Doeu o joelho'), semTreino]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  expect(await screen.findByLabelText('Observação deste exercício')).toHaveValue('Doeu o joelho')
  fireEvent.click(screen.getAllByRole('button', { name: 'Terminar treino' })[0])
  fireEvent.click(screen.getByRole('button', { name: 'Concluir' }))
  await waitFor(() => expect(chamadas).toHaveLength(3))
  expect(chamadas[1]).toMatchObject({ url: '/api/academia/sessoes/3/exercicios/11/observacao', corpo: { observacao: 'Doeu o joelho' } })
  expect(chamadas[2].url).toBe('/api/academia/sessoes/3/concluir')
  expect(localStorage.length).toBe(0)
})

it('sem sinal, a observação não se perde', async () => {
  respostas = [comObservacao(null)]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: 'Anotar observação' }))
  fireEvent.change(screen.getByLabelText('Observação deste exercício'), { target: { value: 'Ombro' } })
  vi.stubGlobal('fetch', () => Promise.reject(new TypeError('Failed to fetch')))
  fireEvent.click(screen.getByRole('button', { name: 'Salvar' }))
  expect(await screen.findByText(/ficou guardado neste aparelho/)).toBeInTheDocument()
  expect(screen.getByLabelText('Observação deste exercício')).toHaveValue('Ombro')
  expect(localStorage.getItem('nexus.observacao.11')).toBe('Ombro')
})

const corte = { musculo: 'tríceps', porque: 'O treino teria 12 séries de tríceps.' }

it('o que o app tirou por excesso fica fora da lista, com o porquê e a volta', async () => {
  const coice = { ...exercicio, id: 8, nome: 'Coice de teste' }
  const rec = semTreino.recomendacao!
  respostas = [
    { ...semTreino, recomendacao: { ...rec, exercicios: [...rec.exercicios, { exercicio: coice, alvo: alvoA, ultima_vez: null, progressao: null, tirar: corte }] } },
    comTreino([]),
  ]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  expect(await screen.findByText(corte.porque)).toBeInTheDocument()
  expect(screen.getByText(/· 1 exercício ·/)).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Fazer mesmo assim' }))
  expect(screen.getByText(/· 2 exercícios ·/)).toBeInTheDocument()
  fireEvent.click(screen.getAllByRole('button', { name: /Começar treino/ })[0])
  await waitFor(() => expect(chamadas).toHaveLength(2))
  expect(chamadas[1].corpo).toMatchObject({ sem_enxugar: true })
})

it('com o treino aberto, a sugestão de tirar é aceita num toque', async () => {
  const aberto = comTreino([])
  const item = aberto.sessao!.exercicios[0]
  const com = (mais: object): Estado => ({ ...aberto, sessao: { ...aberto.sessao!, exercicios: [{ ...item, ...mais }] } })
  respostas = [com({ tirar: corte }), com({ tirado: true, pulado: 'Tirado pelo app: tríceps' })]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: 'Tirar de hoje' }))
  expect(await screen.findByText('Tirado pelo app: tríceps')).toBeInTheDocument()
  expect(chamadas[1]).toEqual({ url: '/api/academia/sessoes/3/exercicios/11/excesso', metodo: 'PUT', corpo: { tirar: true } })
})

it('trocar mostra os aprovados com o motivo, cadastra o que falta e deixa o catálogo atrás de um botão', async () => {
  const estado = comTreino([])
  estado.sessao!.exercicios[0].trocas = [
    { exercicio_id: null, nome: 'Hack de teste', motivo: 'Mesmos músculos.' },
    { exercicio_id: 9, nome: 'Afundo de teste', motivo: 'Só com halteres.' },
  ]
  const trocado = comTreino([])
  trocado.sessao!.exercicios[0].exercicio = { ...exercicio, id: 20, nome: 'Hack de teste' }
  respostas = [estado, trocado]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  fireEvent.click(await screen.findByRole('button', { name: /Trocar por outro exercício/ }))
  expect(screen.getByText('Só com halteres.')).toBeInTheDocument()
  expect(screen.getByText(/O plano não muda/)).toBeInTheDocument()
  // Abrir o painel não carrega o catálogo.
  expect(chamadas).toHaveLength(1)
  fireEvent.click(screen.getByRole('button', { name: /Hack de teste/ }))
  await screen.findByRole('heading', { name: 'Hack de teste' })
  expect(chamadas[1]).toEqual({ url: '/api/academia/sessoes/3/exercicios/11/trocar', metodo: 'POST', corpo: { aprovado: 'Hack de teste' } })

  // Sem lista aprovada, abre direto o catálogo.
  respostas = [{ exercicios: [] } as unknown as Estado]
  fireEvent.click(screen.getByRole('button', { name: /Trocar por outro exercício/ }))
  expect(await screen.findByPlaceholderText('Buscar exercício')).toBeInTheDocument()
})

it('vindo do Progresso, abre no exercício pedido e já pergunta quanto sobrava', async () => {
  const estado = comTreino([])
  const primeiro = estado.sessao!.exercicios[0]
  estado.sessao!.exercicios.push({
    ...primeiro, id: 12, posicao: 2, exercicio: { ...exercicio, id: 8, nome: 'Tríceps de teste' }, parado: { causa: 'sem_sobra', sugestao: '' },
  })
  respostas = [estado]
  render(
    <MemoryRouter initialEntries={['/treino?exercicio=8']}>
      <Treino />
    </MemoryRouter>,
  )
  expect(await screen.findByRole('region', { name: 'Tríceps de teste' })).toHaveTextContent('Este exercício parou de evoluir.')
  expect(screen.getByRole('button', { name: '4+' })).toBeInTheDocument()
})

it('série de aquecimento não muda a carga sugerida e não conta como concluída na lista', async () => {
  const estado = comTreino([
    { id: 50, numero: 1, carga_kg: 40, reps: 15, rir: null, aquecimento: true },
    { id: 51, numero: 2, carga_kg: 60, reps: 10, rir: null, aquecimento: true },
    { id: 52, numero: 3, carga_kg: 80, reps: 8, rir: null, aquecimento: true },
  ])
  estado.sessao!.exercicios[0].progressao = { acao: 'manter', carga_anterior_kg: 120, carga_kg: 120, reps_alvo: 12 }
  respostas = [estado]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  await screen.findByRole('heading', { name: 'Leg press de teste' })
  // A carga sugerida continua sendo 60 de cada lado (120 kg), não o aquecimento (40 kg / 80 kg).
  expect((screen.getByLabelText('Peso de cada lado (kg)') as HTMLInputElement).value).toBe('60')
  expect((screen.getByLabelText('Repetições') as HTMLInputElement).value).toBe('')
  // Lista lateral conta 0 de 3 séries válidas, não 3 de 3.
  expect(screen.getByText('0 de 3 séries')).toBeInTheDocument()
})

it('ao cumprir a meta de séries, oferece ir para o próximo exercício ou fazer série extra', async () => {
  const estado = comDois(null)
  estado.sessao!.exercicios[0].series = [
    { id: 50, numero: 1, carga_kg: 120, reps: 12, rir: null },
    { id: 51, numero: 2, carga_kg: 120, reps: 12, rir: null },
    { id: 52, numero: 3, carga_kg: 120, reps: 12, rir: null },
  ]
  respostas = [estado]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  // Como o 1º já está concluído, abre no 2º; voltamos ao 1º para ver o cartão de meta cumprida.
  await screen.findByRole('heading', { name: 'Flexora de teste' })
  fireEvent.click(screen.getAllByRole('button', { name: /Leg press de teste/ })[0])
  expect(await screen.findByText('Meta cumprida (3 de 3 séries)')).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Fazer série extra' }))
  expect(screen.getByRole('button', { name: 'Salvar série 4' })).toBeInTheDocument()
})

it('sem sinal, a série aparece marcada como aguardando sinal e impede concluir antes de sincronizar', async () => {
  respostas = [comTreino([])]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  await screen.findByRole('heading', { name: 'Leg press de teste' })
  fireEvent.change(screen.getByLabelText('Repetições'), { target: { value: '10' } })
  vi.stubGlobal('fetch', () => Promise.reject(new TypeError('Failed to fetch')))
  fireEvent.click(screen.getByRole('button', { name: 'Salvar série 1' }))
  expect(await screen.findByText('Aguardando sinal')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Salvar série 2' })).toBeInTheDocument()

  fireEvent.click(screen.getAllByRole('button', { name: 'Terminar treino' })[0])
  fireEvent.click(screen.getByRole('button', { name: 'Concluir' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Ainda há séries guardadas offline')
})

it('permite iniciar o timer de descanso manualmente', async () => {
  respostas = [comTreino([])]
  render(
    <MemoryRouter>
      <Treino />
    </MemoryRouter>,
  )
  await screen.findByRole('heading', { name: 'Leg press de teste' })
  fireEvent.click(screen.getByRole('button', { name: 'Descanso' }))
  expect((await screen.findAllByRole('timer', { name: 'Descanso' }))[0]).toHaveTextContent('2:00')
})
