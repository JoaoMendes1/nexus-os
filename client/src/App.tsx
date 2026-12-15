import { createBrowserRouter, RouterProvider } from 'react-router'
import { ROTAS } from './app/rotas'
import { ProvedorSessao } from './auth/ProvedorSessao'

const router = createBrowserRouter(ROTAS)

export function App() {
  return (
    <ProvedorSessao>
      <RouterProvider router={router} />
    </ProvedorSessao>
  )
}
