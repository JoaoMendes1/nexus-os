import { startAuthentication, startRegistration } from '@simplewebauthn/browser'
import { api, ErroApi } from '../api/cliente'

// Cadastro e entrada com passkey: o servidor sorteia o desafio, o aparelho assina com
// biometria ou PIN, e o servidor confere a assinatura.

export async function cadastrarPasskey(dados: { codigo?: string; nome?: string } = {}) {
  const opcoes = await api<Parameters<typeof startRegistration>[0]['optionsJSON']>('/api/auth/cadastro/inicio', {
    metodo: 'POST',
    corpo: dados,
  })
  const resposta = await startRegistration({ optionsJSON: opcoes })
  await api('/api/auth/cadastro/fim', { metodo: 'POST', corpo: resposta })
}

export async function entrarComPasskey() {
  const opcoes = await api<Parameters<typeof startAuthentication>[0]['optionsJSON']>('/api/auth/entrada/inicio', {
    metodo: 'POST',
  })
  const resposta = await startAuthentication({ optionsJSON: opcoes })
  await api('/api/auth/entrada/fim', { metodo: 'POST', corpo: resposta })
}

// Traduz o erro de uma tentativa em uma frase para a tela.
export function mensagemDeErro(erro: unknown): string {
  if (erro instanceof ErroApi) return erro.message
  if (erro instanceof Error && erro.name === 'NotAllowedError') {
    return 'A passkey foi cancelada ou o tempo acabou. Tente de novo.'
  }
  if (erro instanceof Error && erro.name === 'InvalidStateError') {
    return 'Este aparelho já tem uma passkey cadastrada nesta conta.'
  }
  return 'Não deu certo. Confira a conexão e tente de novo.'
}
