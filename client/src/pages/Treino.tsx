import { Dumbbell } from 'lucide-react'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { EstadoVazio } from '../components/ui/EstadoVazio'

export function Treino() {
  return (
    <>
      <CabecalhoPagina titulo="Treino" />
      <EstadoVazio
        Icone={Dumbbell}
        titulo="Nenhum treino em andamento"
        texto="A sessão ao vivo, série por série, chega na próxima etapa do MVP."
      />
    </>
  )
}
