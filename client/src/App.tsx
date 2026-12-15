import { createBrowserRouter, RouterProvider } from 'react-router'
import { ROTAS } from './app/rotas'

const router = createBrowserRouter(ROTAS)

export function App() {
  return <RouterProvider router={router} />
}
