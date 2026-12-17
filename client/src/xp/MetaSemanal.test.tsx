import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, expect, it, vi } from 'vitest'
import { MetaSemanal } from './MetaSemanal'

const pedidos: { metodo: string; corpo: unknown }[] = []

beforeEach(() => {
  pedidos.length = 0
  let meta = 4
  vi.stubGlobal('fetch', async (_url: string, init?: RequestInit) => {
    const metodo = init?.method ?? 'GET'
    const corpo = init?.body ? JSON.parse(init.body as string) : null
    pedidos.push({ metodo, corpo })
    if (metodo === 'PUT') meta = corpo.dias
    return new Response(JSON.stringify({ semana: { meta, meta_cumprida: meta <= 3 } }), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
})

it('mostra a meta atual e salva a nova', async () => {
  render(<MetaSemanal />)
  expect(await screen.findByRole('radio', { name: '4 dias', checked: true })).toBeInTheDocument()
  fireEvent.click(screen.getByRole('radio', { name: '3 dias' }))
  expect(await screen.findByText('Meta salva. Esta semana já bateu a meta!')).toBeInTheDocument()
  expect(screen.getByRole('radio', { name: '3 dias' })).toHaveAttribute('aria-checked', 'true')
  expect(pedidos.at(-1)).toEqual({ metodo: 'PUT', corpo: { dias: 3 } })
})
