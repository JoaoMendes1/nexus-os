import { CalendarDays, TrendingUp, ClipboardList, Dumbbell, House, Settings, type LucideIcon } from 'lucide-react'

export type ItemNavegacao = {
  para: string
  rotulo: string
  Icone: LucideIcon
}

// Ordem e nomes das telas, usados pela barra inferior e pelo menu lateral.
export const NAVEGACAO: ItemNavegacao[] = [
  { para: '/', rotulo: 'Início', Icone: House },
  { para: '/treino', rotulo: 'Treino', Icone: Dumbbell },
  { para: '/agenda', rotulo: 'Agenda', Icone: CalendarDays },
  { para: '/progresso', rotulo: 'Progresso', Icone: TrendingUp },
  { para: '/planos', rotulo: 'Plano', Icone: ClipboardList },
  { para: '/ajustes', rotulo: 'Ajustes', Icone: Settings },
]
