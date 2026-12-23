import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router'
import { expect, it, vi } from 'vitest'
import { ResponderSobra } from './ResponderSobra'

// Dados inventados.
it('grava só o que foi respondido e volta para a análise', async () => {
  let enviado: unknown
  vi.stubGlobal('fetch', async (_url: string, init?: RequestInit) => {
    if (init?.method === 'PUT') {
      enviado = JSON.parse(String(init.body))
      return new Response(null, { status: 204 })
    }
    const corpo = {
      exercicio: { id: 5, nome: 'Tríceps de teste', grupo: null, equipamento: null, unidade_carga: 'kg', unidade_reps: 'reps', incremento_kg: null, por_lado: false },
      data: '2026-12-10T12:00:00Z',
      series: [{ id: 31, carga_kg: 20, reps: 8, rir: null }, { id: 32, carga_kg: 20, reps: 7, rir: null }],
    }
    return new Response(JSON.stringify(corpo), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
  render(
    <MemoryRouter initialEntries={['/treino/sobra/2/5']}>
      <Routes>
        <Route path="/treino/sobra/:sessao/:exercicio" element={<ResponderSobra />} />
        <Route path="/progresso" element={<p>análise</p>} />
      </Routes>
    </MemoryRouter>,
  )
  const salvar = await screen.findByRole('button', { name: 'Salvar' })
  expect(salvar).toBeDisabled()
  fireEvent.click(screen.getAllByRole('button', { name: '2' })[1])
  fireEvent.click(salvar)
  expect(await screen.findByText('análise')).toBeInTheDocument()
  expect(enviado).toEqual({ series: [{ id: 32, rir: 2 }] })
})
