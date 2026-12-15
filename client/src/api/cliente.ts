// Chamadas à API do próprio servidor. O cookie de sessão vai sozinho (mesma origem).

export class ErroApi extends Error {
  readonly status: number
  // Lista de problemas, quando o servidor manda (ex.: importação com vários erros).
  readonly detalhes: string[]
  constructor(status: number, mensagem: string, detalhes: string[] = []) {
    super(mensagem)
    this.status = status
    this.detalhes = detalhes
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
    const detalhes = dados && Array.isArray(dados.erros) ? dados.erros.filter((e: unknown) => typeof e === 'string') : []
    throw new ErroApi(resposta.status, mensagem, detalhes)
  }
  return dados as T
}
