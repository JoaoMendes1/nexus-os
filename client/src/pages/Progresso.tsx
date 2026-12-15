import { ChartLine } from 'lucide-react'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { EstadoVazio } from '../components/ui/EstadoVazio'

export function Progresso() {
  return (
    <>
      <CabecalhoPagina titulo="Progresso" />
      <EstadoVazio
        Icone={ChartLine}
        titulo="Sem histórico ainda"
        texto="Os gráficos por exercício e os recordes aparecem depois dos primeiros treinos registrados."
      />
    </>
  )
}
