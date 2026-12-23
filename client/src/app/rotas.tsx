import type { RouteObject } from 'react-router'
import { Shell } from '../components/layout/Shell'
import { Agenda } from '../pages/Agenda'
import { Ajustes } from '../pages/Ajustes'
import { Corpo } from '../pages/Corpo'
import { Conectar } from '../pages/Conectar'
import { Inicio } from '../pages/Inicio'
import { Planos } from '../pages/Planos'
import { Progresso } from '../pages/Progresso'
import { RegistrarTreino } from '../pages/RegistrarTreino'
import { ResponderSobra } from '../pages/ResponderSobra'
import { Treino } from '../pages/Treino'

// Rotas do app. Toda rota nova também entra no NAVEGACAO (app/navegacao.ts) se tiver lugar no menu.
export const ROTAS: RouteObject[] = [
  // Tela de consentimento do app do Claude: sozinha, sem o menu do app.
  { path: '/conectar', element: <Conectar /> },
  {
    element: <Shell />,
    children: [
      { path: '/', element: <Inicio /> },
      { path: '/treino', element: <Treino /> },
      { path: '/treino/registrar', element: <RegistrarTreino /> },
      { path: '/treino/editar/:sessao', element: <RegistrarTreino /> },
      { path: '/treino/sobra/:sessao/:exercicio', element: <ResponderSobra /> },
      { path: '/agenda', element: <Agenda /> },
      { path: '/progresso', element: <Progresso /> },
      { path: '/progresso/:exercicio', element: <Progresso /> },
      { path: '/corpo', element: <Corpo /> },
      { path: '/planos', element: <Planos /> },
      { path: '/ajustes', element: <Ajustes /> },
    ],
  },
]
