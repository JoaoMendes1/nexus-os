import { createContext, useContext } from 'react'

// Abre o assistente de voz, que vive no Shell. Null fora dele (testes, telas sem menu).
export const AssistenteContext = createContext<(() => void) | null>(null)

export function useAbrirAssistente() {
  return useContext(AssistenteContext)
}
