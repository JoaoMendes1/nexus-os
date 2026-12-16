import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, expect, it, vi } from 'vitest'
import { CodigosRecuperacao } from './CodigosRecuperacao'

const chamadas: string[] = []

beforeEach(() => {
  chamadas.length = 0
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    chamadas.push(`${init?.method ?? 'GET'} ${url}`)
    const corpo = url.endsWith('/gerar')
      ? { codigos: ['AAAA-BBBB-CCCC-DDDD', 'EEEE-FFFF-GGGG-HHHH'] }
      : { restantes: 2, total: 10 }
    return new Response(JSON.stringify(corpo), { status: url.endsWith('/gerar') ? 201 : 200 })
  })
})

it('avisa quando restam poucos e pede confirmação antes de trocar os códigos', async () => {
  render(<CodigosRecuperacao />)
  expect(await screen.findByRole('status')).toHaveTextContent('2 de 10 códigos ainda valem. Gere novos.')

  fireEvent.click(screen.getByRole('button', { name: /Gerar códigos novos/ }))
  expect(screen.getByText(/deixam de valer/)).toBeInTheDocument()
  expect(chamadas).toEqual(['GET /api/auth/recuperacao'])

  fireEvent.click(screen.getByRole('button', { name: 'Gerar novos' }))
  expect(await screen.findByText('AAAA-BBBB-CCCC-DDDD')).toBeInTheDocument()
  expect(screen.getByText(/não aparecem de novo/)).toBeInTheDocument()
  expect(chamadas[1]).toBe('POST /api/auth/recuperacao/gerar')
})
