// Chamadas à API do próprio servidor. O cookie de sessão vai sozinho (mesma origem).

export class ErroApi extends Error {
  readonly status: number
  constructor(status: number, mensagem: string) {
    super(mensagem)
    this.status = status
  }
}

type Metodo = 'GET' | 'POST' | 'PUT' | 'DELETE'

export async function api<T>(caminho: string, opcoes: { metodo?: Metodo; corpo?: unknown } = {}): Promise<T> {
  const metodo = opcoes.metodo ?? 'GET'
  // POST e PUT vão sempre como JSON, mesmo sem corpo: o servidor recusa outro formato. Um
  // formulário de outro site não consegue mandar JSON sem o navegador pedir licença antes
  // (CORS), o que fecha a porta para CSRF.
  const comCorpo = metodo === 'POST' || metodo === 'PUT'
  const resposta = await fetch(caminho, {
    method: metodo,
    credentials: 'same-origin',
    headers: comCorpo ? { 'Content-Type': 'application/json' } : undefined,
    body: comCorpo ? JSON.stringify(opcoes.corpo ?? {}) : undefined,
  })
  if (resposta.status === 204) return undefined as T

  const dados = await resposta.json().catch(() => null)
  if (!resposta.ok) {
    const mensagem = dados && typeof dados.erro === 'string' ? dados.erro : 'O servidor não respondeu como esperado.'
    throw new ErroApi(resposta.status, mensagem)
  }
  return dados as T
}
