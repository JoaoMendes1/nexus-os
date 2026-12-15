import { render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { ProvedorSessao } from './ProvedorSessao'

// Responde cada caminho com o status e o corpo dados.
function servidor(rotas: Record<string, [number, unknown]>) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (caminho: string) => {
      const [status, corpo] = rotas[caminho] ?? [404, { erro: 'rota não encontrada' }]
      return new Response(JSON.stringify(corpo), { status, headers: { 'Content-Type': 'application/json' } })
    }),
  )
}

afterEach(() => vi.unstubAllGlobals())

it('logado: mostra o app', async () => {
  servidor({ '/api/eu': [200, { id: '1', nome: 'João' }] })
  render(<ProvedorSessao>app aberto</ProvedorSessao>)
  expect(await screen.findByText('app aberto')).toBeInTheDocument()
})

it('sem sessão e sem usuário: abre o primeiro acesso', async () => {
  servidor({ '/api/eu': [401, { erro: 'você não está logado' }], '/api/auth/estado': [200, { primeiroAcesso: true }] })
  render(<ProvedorSessao>app aberto</ProvedorSessao>)
  expect(await screen.findByRole('button', { name: 'Criar passkey' })).toBeInTheDocument()
  expect(screen.getByLabelText('Código de primeiro acesso')).toBeInTheDocument()
  expect(screen.queryByText('app aberto')).not.toBeInTheDocument()
})

it('sem sessão e com usuário: pede a passkey', async () => {
  servidor({ '/api/eu': [401, { erro: 'você não está logado' }], '/api/auth/estado': [200, { primeiroAcesso: false }] })
  render(<ProvedorSessao>app aberto</ProvedorSessao>)
  expect(await screen.findByRole('button', { name: 'Entrar com passkey' })).toBeInTheDocument()
  expect(screen.queryByLabelText('Código de primeiro acesso')).not.toBeInTheDocument()
})

it('servidor fora: avisa em vez de mostrar a entrada', async () => {
  servidor({ '/api/eu': [503, { erro: 'banco fora' }] })
  render(<ProvedorSessao>app aberto</ProvedorSessao>)
  expect(await screen.findByRole('alert')).toHaveTextContent('O servidor não respondeu')
})
