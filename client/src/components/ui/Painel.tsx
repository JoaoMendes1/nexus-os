import { X } from 'lucide-react'
import { motion } from 'motion/react'
import type { ReactNode } from 'react'
import { mola } from '../movimento/molas'

// Painel que sobe por cima da tela (celular: preso embaixo; maior: no centro). O fundo escurece
// e desfoca aos poucos; ao fechar, desce de volta, desde que quem abre use AnimatePresence.
export function Painel({ titulo, aoFechar, children }: { titulo: string; aoFechar: () => void; children: ReactNode }) {
  return (
    <motion.div
      className="fixed inset-0 z-20 flex items-end justify-center bg-[color-mix(in_srgb,var(--color-text)_40%,transparent)] sm:items-center"
      initial={{ opacity: 0, backdropFilter: 'blur(0px)' }}
      animate={{ opacity: 1, backdropFilter: 'blur(6px)' }}
      exit={{ opacity: 0, backdropFilter: 'blur(0px)' }}
      transition={{ duration: 0.25 }}
      onClick={(e) => {
        if (e.target === e.currentTarget) aoFechar()
      }}
    >
      <motion.section
        role="dialog"
        aria-modal="true"
        aria-label={titulo}
        initial={{ opacity: 0, y: 40, scale: 0.96 }}
        animate={{ opacity: 1, y: 0, scale: 1 }}
        exit={{ opacity: 0, y: 40, scale: 0.96 }}
        transition={mola.padrao}
        className="flex max-h-[85dvh] w-full max-w-md flex-col gap-3 rounded-t-3xl border border-border bg-surface p-5 pb-[max(1.25rem,env(safe-area-inset-bottom))] sm:rounded-3xl"
      >
        <header className="flex items-center justify-between gap-2">
          <h2 className="font-display text-lg font-semibold">{titulo}</h2>
          <button type="button" onClick={aoFechar} className="rounded-lg p-2 text-text-muted" aria-label="Fechar">
            <X aria-hidden="true" className="size-5" />
          </button>
        </header>
        {children}
      </motion.section>
    </motion.div>
  )
}
