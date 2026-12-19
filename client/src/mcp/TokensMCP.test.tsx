import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, expect, it, vi } from 'vitest'
import { TokensMCP } from './TokensMCP'

// Dados inventados; o token abaixo não vale em lugar nenhum.
let respostas: unknown[] = []
const chamadas: { url: string; metodo: string; corpo: unknown }[] = []

beforeEach(() => {
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push({ url, metodo: init?.method ?? 'GET', corpo: init?.body ? JSON.parse(String(init.body)) : undefined })
    const corpo = respostas.shift()
    return new Response(corpo === undefined ? null : JSON.stringify(corpo), {
      status: corpo === undefined ? 204 : 200,
      headers: { 'Content-Type': 'application/json' },
    })
  })
})

const token = { id: 3, nome: 'Claude Code no PC', escopos: ['ler', 'registrar'], criado_em: '2026-12-15T18:00:00Z', usado_em: null }

it('criar mostra o comando do Claude Code uma vez, com o token', async () => {
  respostas = [{ tokens: [], acoes: [] }, { token: 'nxs_teste' }, { tokens: [token], acoes: [] }]
  render(<TokensMCP />)
  fireEvent.click(await screen.findByRole('button', { name: /Criar token/ }))
  const status = await screen.findByRole('status')
  expect(status).toHaveTextContent('claude mcp add --transport http nexus-os')
  expect(status).toHaveTextContent('/mcp --header "Authorization: Bearer nxs_teste"')
  expect(chamadas[1]).toEqual({ url: '/api/mcp/tokens', metodo: 'POST', corpo: { nome: 'Claude Code no PC', escopos: ['ler', 'registrar'] } })
  fireEvent.click(screen.getByRole('button', { name: 'Já guardei' }))
  expect(screen.queryByText(/nxs_teste/)).not.toBeInTheDocument()
})

it('só consulta quando a caixa de registrar fica desmarcada', async () => {
  respostas = [{ tokens: [], acoes: [] }, { token: 'nxs_teste' }, { tokens: [], acoes: [] }]
  render(<TokensMCP />)
  fireEvent.click(await screen.findByRole('checkbox'))
  fireEvent.click(screen.getByRole('button', { name: /Criar token/ }))
  await waitFor(() => expect(chamadas[1]?.corpo).toEqual({ nome: 'Claude Code no PC', escopos: ['ler'] }))
})

it('revogar pede para segurar o botão', async () => {
  respostas = [{ tokens: [token], acoes: [] }, undefined, { tokens: [], acoes: [] }]
  render(<TokensMCP />)
  fireEvent.click(await screen.findByRole('button', { name: 'Revogar Claude Code no PC' }))
  expect(chamadas).toHaveLength(1)
  fireEvent.pointerDown(screen.getByRole('button', { name: 'Revogar Claude Code no PC' }))
  await waitFor(() => expect(chamadas[1]).toEqual({ url: '/api/mcp/tokens/3', metodo: 'DELETE', corpo: undefined }))
})
