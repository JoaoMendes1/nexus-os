import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, expect, it, vi } from 'vitest'
import { URL_CLAUDE, useAppClaudeConectado } from './conexaoClaude'
import { LinkClaude } from './LinkClaude'

// Dados inventados.
function respondeTokens(tokens: unknown[]) {
  vi.stubGlobal(
    'fetch',
    async () =>
      new Response(JSON.stringify({ tokens, acoes: [] }), {
        headers: { 'Content-Type': 'application/json' },
      }),
  )
}

afterEach(() => vi.unstubAllGlobals())

function Atalho() {
  const conectado = useAppClaudeConectado()
  return (
    <LinkClaude conectado={conectado} className="">
      Falar com o Claude
    </LinkClaude>
  )
}

const abrir = () =>
  render(
    <MemoryRouter>
      <Atalho />
    </MemoryRouter>,
  )

const base = {
  id: 1,
  escopos: ['ler', 'registrar'],
  criado_em: '2026-12-16T10:00:00Z',
  usado_em: null,
}

it('com o app do Claude conectado, abre o Claude numa nova aba', async () => {
  respondeTokens([{ ...base, nome: 'Claude', app_claude: true }])
  abrir()
  // Até a resposta chegar, o atalho aponta para Ajustes; depois vira o link externo.
  await waitFor(() => expect(screen.getByRole('link', { name: 'Falar com o Claude' })).toHaveAttribute('href', URL_CLAUDE))
  const link = screen.getByRole('link', { name: 'Falar com o Claude' })
  expect(link).toHaveAttribute('target', '_blank')
  expect(link).toHaveAttribute('rel', 'noopener noreferrer')
})

it('só com token do Claude Code, continua levando a Ajustes', async () => {
  const fetch = vi.fn(
    async () =>
      new Response(
        JSON.stringify({
          tokens: [{ ...base, nome: 'Claude Code no PC', app_claude: false }],
          acoes: [],
        }),
      ),
  )
  vi.stubGlobal('fetch', fetch)
  abrir()
  await waitFor(() => expect(fetch).toHaveBeenCalled())
  expect(screen.getByRole('link', { name: 'Falar com o Claude' })).toHaveAttribute('href', '/ajustes#claude')
})

it('se a consulta falhar, leva a Ajustes', async () => {
  vi.stubGlobal('fetch', async () => {
    throw new Error('sem rede')
  })
  abrir()
  expect(screen.getByRole('link', { name: 'Falar com o Claude' })).toHaveAttribute('href', '/ajustes#claude')
})

it('o endereço do Claude não tem query nem #, senão o iPhone não abre o app', () => {
  expect(URL_CLAUDE).toBe('https://claude.ai/new')
})
