import { ClipboardList } from 'lucide-react'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { EstadoVazio } from '../components/ui/EstadoVazio'

export function Planos() {
  return (
    <>
      <CabecalhoPagina titulo="Planos" />
      <EstadoVazio
        Icone={ClipboardList}
        titulo="Nenhum plano cadastrado"
        texto="O plano PPL entra pelo seed, com os exercícios e as cargas de referência."
      />
    </>
  )
}
