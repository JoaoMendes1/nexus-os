import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, expect, it, vi } from 'vitest'
import { ImportarDados } from './ImportarDados'

let resposta: { status: number; corpo: unknown }
let enviado: unknown

beforeEach(() => {
  enviado = undefined
  vi.stubGlobal('fetch', async (_url: string, init?: RequestInit) => {
    enviado = JSON.parse(String(init?.body))
    return new Response(JSON.stringify(resposta.corpo), { status: resposta.status })
  })
})

function escolher(conteudo: string) {
  const input = document.querySelector('input[type=file]') as HTMLInputElement
  fireEvent.change(input, { target: { files: [new File([conteudo], 'plano.json', { type: 'application/json' })] } })
}

it('envia o JSON e mostra o resumo', async () => {
  resposta = { status: 200, corpo: { resumo: { exercicios: 3, treinos: 2, sessoes: 1, sessoes_puladas: 1, series: 4 } } }
  render(<ImportarDados />)
  escolher('{"exercicios":[]}')
  expect(await screen.findByRole('status')).toHaveTextContent('3 exercícios, 2 treinos no plano, 1 treinos do histórico')
  expect(screen.getByRole('status')).toHaveTextContent('1 já estavam no app')
  expect(enviado).toEqual({ exercicios: [] })
})

it('mostra cada erro do arquivo, com o lugar', async () => {
  resposta = {
    status: 400,
    corpo: { erro: 'o arquivo tem erros; nada foi importado', erros: ['historico[0]: data inválida (use 2026-12-14)'] },
  }
  render(<ImportarDados />)
  escolher('{}')
  const alerta = await screen.findByRole('alert')
  expect(alerta).toHaveTextContent('nada foi importado')
  expect(alerta).toHaveTextContent('historico[0]: data inválida')
})

it('recusa arquivo que não é JSON sem chamar o servidor', async () => {
  render(<ImportarDados />)
  escolher('isto não é json')
  expect(await screen.findByRole('alert')).toHaveTextContent('não é um JSON válido')
  expect(enviado).toBeUndefined()
})
