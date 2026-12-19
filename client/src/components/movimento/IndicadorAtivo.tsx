import { motion } from 'motion/react'
import { mola } from './molas'

// Fundo do item ativo de um grupo (aba, menu, seletor). Todos os itens do grupo usam o mesmo
// `grupo`: ao trocar de item, o fundo desliza de um para o outro em vez de sumir e aparecer.
// O item precisa de `relative` e o texto dele de `relative` também, para ficar por cima.
export function IndicadorAtivo({ grupo, className }: { grupo: string; className: string }) {
  return <motion.span aria-hidden="true" layoutId={grupo} transition={mola.deslize} className={`absolute inset-0 ${className}`} />
}
