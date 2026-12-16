// Regras do tema. O script no index.html aplica a mesma regra antes de o React subir,
// para a página não piscar no tema errado.

export type PreferenciaTema = 'sistema' | 'claro' | 'escuro'
export type Tema = 'claro' | 'escuro'

export const CHAVE_TEMA = 'tema'

export function lerPreferencia(storage: Pick<Storage, 'getItem'>): PreferenciaTema {
  try {
    const salvo = storage.getItem(CHAVE_TEMA)
    return salvo === 'claro' || salvo === 'escuro' ? salvo : 'sistema'
  } catch {
    // Navegação privada em alguns navegadores bloqueia o localStorage.
    return 'sistema'
  }
}

export function resolverTema(preferencia: PreferenciaTema, sistemaPrefereEscuro: boolean): Tema {
  if (preferencia === 'sistema') return sistemaPrefereEscuro ? 'escuro' : 'claro'
  return preferencia
}

export function aplicarTema(raiz: HTMLElement, tema: Tema) {
  raiz.dataset.tema = tema
}
