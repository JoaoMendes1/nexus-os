import { useEffect, useState } from 'react'
import { aplicarTema, CHAVE_TEMA, lerPreferencia, resolverTema, type PreferenciaTema } from './tema'

const consultaEscuro = '(prefers-color-scheme: dark)'

// Guarda a preferência do usuário e mantém o atributo data-tema do <html> em dia,
// inclusive quando o sistema troca de claro para escuro com a preferência "sistema".
export function useTema() {
  const [preferencia, setPreferencia] = useState<PreferenciaTema>(() => lerPreferencia(localStorage))

  useEffect(() => {
    const midia = window.matchMedia(consultaEscuro)
    const atualizar = () => aplicarTema(document.documentElement, resolverTema(preferencia, midia.matches))
    atualizar()
    if (preferencia !== 'sistema') return
    midia.addEventListener('change', atualizar)
    return () => midia.removeEventListener('change', atualizar)
  }, [preferencia])

  const escolher = (nova: PreferenciaTema) => {
    try {
      if (nova === 'sistema') localStorage.removeItem(CHAVE_TEMA)
      else localStorage.setItem(CHAVE_TEMA, nova)
    } catch {
      // Sem localStorage, a escolha vale só até fechar a aba.
    }
    setPreferencia(nova)
  }

  return { preferencia, escolher }
}
