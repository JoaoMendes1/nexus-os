import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import { Conectar } from './Conectar'

// Dados inventados.
let enviado: Record<string, unknown> | null = null
const assign = vi.fn()

beforeEach(() => {
  enviado = null
  assign.mockReset()
  vi.stubGlobal('location', { ...window.location, assign })
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    let corpo: unknown = { cliente: 'Claude', destino: 'claude.ai', no_proprio: false, escopos: ['ler', 'registrar'] }
    if (url === '/api/oauth/consentir') {
      enviado = JSON.parse(String(init?.body))
      corpo = { redirecionar: 'https://claude.ai/api/mcp/auth_callback?code=nxc_x&state=s' }
    }
    return new Response(JSON.stringify(corpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
})

it('mostra quem pede e para onde volta, e permitir manda o pedido inteiro de volta ao servidor', async () => {
  render(
    <MemoryRouter initialEntries={['/conectar?client_id=nxcl_a&state=s&code_challenge=abc&redirect_uri=https%3A%2F%2Fclaude.ai%2Fapi%2Fmcp%2Fauth_callback']}>
      <Conectar />
    </MemoryRouter>,
  )
  expect(await screen.findByText('Claude quer usar o seu NexusOS')).toBeInTheDocument()
  expect(screen.getByText('claude.ai')).toBeInTheDocument()
  expect(screen.getByText(/Registrar treinos/)).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Permitir' }))
  await vi.waitFor(() => expect(assign).toHaveBeenCalledWith('https://claude.ai/api/mcp/auth_callback?code=nxc_x&state=s'))
  expect(enviado).toMatchObject({ permitir: true, client_id: 'nxcl_a', state: 's', code_challenge: 'abc' })
})
