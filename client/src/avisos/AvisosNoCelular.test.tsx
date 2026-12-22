import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { AvisosNoCelular } from './AvisosNoCelular'

// Dados inventados. O jsdom não tem Web Push: o teste põe no lugar um navegador de mentira.
const chamadas: { url: string; metodo: string; corpo?: unknown }[] = []
let inscricao: { endpoint: string; unsubscribe: () => Promise<boolean>; toJSON: () => unknown } | null
let statusDoCadastro = 200

beforeEach(() => {
  chamadas.length = 0
  inscricao = null
  statusDoCadastro = 200
  const nova = {
    endpoint: 'https://fcm.googleapis.com/fcm/send/teste',
    unsubscribe: async () => {
      inscricao = null
      return true
    },
    toJSON: () => ({ endpoint: nova.endpoint, keys: { p256dh: 'p', auth: 'a' } }),
  }
  const registro = {
    pushManager: {
      getSubscription: async () => inscricao,
      subscribe: async () => (inscricao = nova),
    },
  }
  vi.stubGlobal('PushManager', class {})
  vi.stubGlobal('Notification', { permission: 'granted', requestPermission: async () => 'granted' })
  Object.defineProperty(navigator, 'serviceWorker', {
    configurable: true,
    value: { ready: Promise.resolve(registro), getRegistration: async () => registro },
  })
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body ? JSON.parse(init.body as string) : undefined })
    if (url.endsWith('/aparelhos') && statusDoCadastro !== 200) return Response.json({ erro: 'Não deu.' }, { status: statusDoCadastro })
    return Response.json({ chave_publica: 'chave', hora: '18:00', aparelhos: inscricao ? 1 : 0 })
  })
})
afterEach(() => {
  vi.unstubAllGlobals()
  Reflect.deleteProperty(navigator, 'serviceWorker')
})

it('liga neste aparelho, muda a hora e desliga', async () => {
  render(<AvisosNoCelular />)
  const ligar = await screen.findByRole('button', { name: 'Ligar avisos neste aparelho' })
  await waitFor(() => expect(ligar).toBeEnabled())
  fireEvent.click(ligar)
  const hora = await screen.findByLabelText('Me lembre às')
  expect(chamadas).toContainEqual({
    url: '/api/avisos/aparelhos',
    metodo: 'POST',
    corpo: { endereco: 'https://fcm.googleapis.com/fcm/send/teste', p256dh: 'p', auth: 'a' },
  })
  fireEvent.change(hora, { target: { value: '20:30' } })
  expect(await screen.findByText('Combinado: aviso às 20:30.')).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Desligar aqui' }))
  expect(await screen.findByRole('button', { name: 'Ligar avisos neste aparelho' })).toBeInTheDocument()
  expect(inscricao).toBeNull()
})

it('se o servidor recusar o cadastro, não fica ligado pela metade', async () => {
  statusDoCadastro = 409
  render(<AvisosNoCelular />)
  const ligar = await screen.findByRole('button', { name: 'Ligar avisos neste aparelho' })
  await waitFor(() => expect(ligar).toBeEnabled())
  fireEvent.click(ligar)
  expect(await screen.findByText('Não deu.')).toBeInTheDocument()
  expect(inscricao).toBeNull()
})
