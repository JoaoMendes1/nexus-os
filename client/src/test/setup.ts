import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

// Sem os globais do Vitest, a Testing Library não limpa sozinha entre um teste e outro.
afterEach(cleanup)
