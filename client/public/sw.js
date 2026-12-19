// Service Worker mínimo para uso offline na academia: guarda a casca do app e os assets com
// hash. Chamadas para /api/* nunca ficam em cache aqui (a fila local de séries cuida do
// registro offline).
const CACHE = 'nexus-os-v1'

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(CACHE).then((cache) => cache.addAll(['/', '/index.html'])).catch(() => undefined),
  )
  self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((chaves) =>
      Promise.all(chaves.filter((k) => k !== CACHE).map((k) => caches.delete(k))),
    ),
  )
  self.clients.claim()
})

self.addEventListener('fetch', (event) => {
  const req = event.request
  if (req.method !== 'GET') return
  const url = new URL(req.url)
  if (url.origin !== self.location.origin) return
  if (url.pathname.startsWith('/api/') || url.pathname.startsWith('/mcp') || url.pathname.startsWith('/oauth')) {
    return
  }

  // Navegação: rede primeiro, cai para o index.html em cache quando está sem sinal.
  if (req.mode === 'navigate') {
    event.respondWith(
      fetch(req)
        .then((res) => {
          const copia = res.clone()
          caches.open(CACHE).then((c) => c.put('/index.html', copia)).catch(() => undefined)
          return res
        })
        .catch(() => caches.match('/index.html')),
    )
    return
  }

  // Assets com hash: cache primeiro, atualiza se não existir.
  if (url.pathname.startsWith('/assets/')) {
    event.respondWith(
      caches.match(req).then((hit) => {
        if (hit) return hit
        return fetch(req).then((res) => {
          if (res.ok) {
            const copia = res.clone()
            caches.open(CACHE).then((c) => c.put(req, copia)).catch(() => undefined)
          }
          return res
        })
      }),
    )
  }
})
