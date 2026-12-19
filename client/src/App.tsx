import { MotionConfig } from 'motion/react'
import { createBrowserRouter, RouterProvider } from 'react-router'
import { ROTAS } from './app/rotas'
import { ProvedorSessao } from './auth/ProvedorSessao'

const router = createBrowserRouter(ROTAS)

export function App() {
  return (
    // reducedMotion="user": com "reduzir movimento" ligado no aparelho, o Motion troca
    // deslocamento e escala por troca direta, e o CSS faz o mesmo (index.css).
    <MotionConfig reducedMotion="user">
      <ProvedorSessao>
        <RouterProvider router={router} />
      </ProvedorSessao>
    </MotionConfig>
  )
}
