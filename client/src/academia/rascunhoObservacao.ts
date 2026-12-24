// Observação digitada e ainda não salva, por exercício do treino. Fica no aparelho para o texto
// não se perder ao trocar de exercício, recarregar a tela ou ficar sem sinal na academia.
const chave = (itemId: number) => `nexus.observacao.${itemId}`

export function lerRascunho(itemId: number): string | null {
  try {
    return localStorage.getItem(chave(itemId))
  } catch {
    return null
  }
}

export function guardarRascunho(itemId: number, texto: string) {
  try {
    if (texto.trim()) localStorage.setItem(chave(itemId), texto)
    else localStorage.removeItem(chave(itemId))
  } catch {
    // armazenamento indisponível
  }
}

export function apagarRascunho(itemId: number) {
  try {
    localStorage.removeItem(chave(itemId))
  } catch {
    // armazenamento indisponível
  }
}
