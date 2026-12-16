/// <reference types="vitest/config" />
import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { NOME_APP, DESCRICAO_APP } from './src/app/nome.ts'

// Gera o manifest do PWA a partir do nome que vive em src/app/nome.ts: trocar o nome do app
// é trocar uma linha, sem um manifest.json escrito à mão para lembrar.
function manifestDoApp(): Plugin {
  const manifest = {
    name: NOME_APP,
    short_name: NOME_APP,
    description: DESCRICAO_APP,
    lang: 'pt-BR',
    start_url: '/',
    scope: '/',
    display: 'standalone',
    // Cores de barra do sistema no celular; precisam ser literais (o manifest não lê CSS).
    // Mesmas do --color-bg escuro e claro em src/index.css.
    background_color: '#12100E',
    theme_color: '#12100E',
    icons: [
      { src: '/icone-192.png', sizes: '192x192', type: 'image/png' },
      { src: '/icone-512.png', sizes: '512x512', type: 'image/png' },
      { src: '/icone-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
    ],
  }
  return {
    name: 'manifest-do-app',
    generateBundle() {
      this.emitFile({
        type: 'asset',
        fileName: 'manifest.webmanifest',
        source: JSON.stringify(manifest, null, 2),
      })
    },
    configureServer(server) {
      server.middlewares.use('/manifest.webmanifest', (_req, res) => {
        res.setHeader('Content-Type', 'application/manifest+json')
        res.end(JSON.stringify(manifest))
      })
    },
    transformIndexHtml: (html) => html.replaceAll('%NOME_APP%', NOME_APP),
  }
}

export default defineConfig({
  plugins: [react(), tailwindcss(), manifestDoApp()],
  server: {
    // Em desenvolvimento, o Vite repassa as chamadas da API para o Go (docker compose ou go run).
    proxy: {
      '/api': 'http://localhost:8080',
      '/health': 'http://localhost:8080',
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
  },
})
