// Chamadas à API do próprio servidor. O cookie de sessão vai sozinho (mesma origem).

export class ErroApi extends Error {
  readonly status: number
  constructor(status: number, mensagem: string) {
    super(mensagem)
    this.status = status
  }
}

export async function api<T>(caminho: string, opcoes: { metodo?: 'GET' | 'POST'; corpo?: unknown } = {}): Promise<T> {
  const resposta = await fetch(caminho, {
    method: opcoes.metodo ?? 'GET',
    credentials: 'same-origin',
    // Toda chamada com corpo é JSON: um formulário de outro site não consegue imitar isso
    // sem o navegador pedir licença antes (CORS), o que fecha a porta para CSRF.
    headers: opcoes.corpo === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: opcoes.corpo === undefined ? undefined : JSON.stringify(opcoes.corpo),
  })
  if (resposta.status === 204) return undefined as T

  const dados = await resposta.json().catch(() => null)
  if (!resposta.ok) {
    const mensagem = dados && typeof dados.erro === 'string' ? dados.erro : 'O servidor não respondeu como esperado.'
    throw new ErroApi(resposta.status, mensagem)
  }
  return dados as T
}
