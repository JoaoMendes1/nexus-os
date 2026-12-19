import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AssistenteComando } from './AssistenteComando'

describe('AssistenteComando', () => {
  it('interpreta comando de texto, mostra prévia e só executa após confirmação', async () => {
    const fetchMock = vi.fn((url: string) => {
      if (url === '/api/ia/estado') {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              groq: false,
              openrouter: false,
              gemini: false,
              voz_disponivel: false,
              embeddings: false,
              fallback_local: true,
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      if (url === '/api/ia/comando') {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              acao: 'mudar_meta',
              resumo: 'Mudar a meta semanal para 6 dias por semana',
              requer_confirmacao: true,
              provedor: 'local',
              transcricao: 'meta 6 dias',
              dados: { dias_meta: 6 },
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      if (url === '/api/ia/executar') {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              ok: true,
              acao: 'mudar_meta',
              mensagem: 'Meta semanal atualizada para 6 dias.',
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      return Promise.reject(new Error(`URL inesperada: ${url}`))
    })
    vi.stubGlobal('fetch', fetchMock)

    const aoExecutar = vi.fn()
    render(<AssistenteComando aberto={true} aoFechar={() => undefined} aoExecutar={aoExecutar} />)

    const input = screen.getByPlaceholderText(/supino 26 cada lado/i)
    fireEvent.change(input, { target: { value: 'meta 6 dias' } })
    fireEvent.click(screen.getByRole('button', { name: /interpretar comando/i }))

    await waitFor(() => {
      expect(screen.getByText('Mudar a meta semanal para 6 dias por semana')).toBeInTheDocument()
    })
    expect(aoExecutar).not.toHaveBeenCalled()

    fireEvent.click(screen.getByRole('button', { name: /confirmar e executar/i }))

    await waitFor(() => {
      expect(screen.getByText('Meta semanal atualizada para 6 dias.')).toBeInTheDocument()
    })
    expect(aoExecutar).toHaveBeenCalledTimes(1)
    vi.unstubAllGlobals()
  })
})
