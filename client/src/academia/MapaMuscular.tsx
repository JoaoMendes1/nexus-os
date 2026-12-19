// Mapa anatômico original em SVG (frente e costas) usando apenas tokens semânticos de cor:
// músculo principal em --color-forca e secundários em --color-xp.

type Props = {
  grupo: string | null | undefined
  secundarios?: string[]
  compacto?: boolean
}

type Regiao =
  | 'peito'
  | 'ombro'
  | 'biceps'
  | 'triceps'
  | 'antebraco'
  | 'abdomen'
  | 'costas'
  | 'lombar'
  | 'gluteos'
  | 'quadriceps'
  | 'posterior'
  | 'panturrilha'

function normalizar(s: string): string {
  return s
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .trim()
}

function mapearRegioes(nome: string | null | undefined): Regiao[] {
  if (!nome) return []
  const n = normalizar(nome)
  if (!n) return []
  const r: Regiao[] = []
  if (n.includes('peito') || n.includes('peitoral')) r.push('peito')
  if (n.includes('ombro') || n.includes('deltoide') || n.includes('trapezio')) r.push('ombro')
  if (n.includes('biceps')) r.push('biceps')
  if (n.includes('triceps')) r.push('triceps')
  if (n.includes('antebraco')) r.push('antebraco')
  if (n.includes('braco')) r.push('biceps', 'triceps')
  if (n.includes('abdom') || n.includes('core')) r.push('abdomen')
  if (n.includes('costa') || n.includes('dorsal')) r.push('costas')
  if (n.includes('lombar')) r.push('lombar')
  if (n.includes('gluteo')) r.push('gluteos')
  if (n.includes('quadriceps')) r.push('quadriceps')
  if (n.includes('posterior') || n.includes('isquio')) r.push('posterior')
  if (n.includes('panturrilha')) r.push('panturrilha')
  if (n.includes('perna')) r.push('quadriceps', 'posterior', 'gluteos', 'panturrilha')
  return r
}

export function MapaMuscular({ grupo, secundarios = [], compacto = false }: Props) {
  const principais = new Set<Regiao>(mapearRegioes(grupo))
  const sec = new Set<Regiao>(secundarios.flatMap((s) => mapearRegioes(s)))

  function cor(regiao: Regiao): string {
    if (principais.has(regiao)) return 'var(--color-forca)'
    if (sec.has(regiao)) return 'color-mix(in srgb, var(--color-xp) 75%, transparent)'
    return 'color-mix(in srgb, var(--color-text-muted) 18%, transparent)'
  }

  const altura = compacto ? 'h-24' : 'h-36'

  return (
    <div className="flex flex-col items-center gap-2">
      <div className="flex items-center justify-center gap-5">
        {/* Frente */}
        <svg viewBox="0 0 100 200" className={altura} aria-label="Mapa muscular frente">
          {/* Cabeça e pescoço */}
          <circle cx="50" cy="18" r="10" fill="color-mix(in srgb, var(--color-text-muted) 22%, transparent)" />
          <rect x="46" y="28" width="8" height="8" rx="3" fill="color-mix(in srgb, var(--color-text-muted) 22%, transparent)" />
          {/* Ombros */}
          <ellipse cx="30" cy="44" rx="9" ry="7" fill={cor('ombro')} />
          <ellipse cx="70" cy="44" rx="9" ry="7" fill={cor('ombro')} />
          {/* Peito */}
          <path d="M36 38 Q50 35 64 38 L62 56 Q50 60 38 56 Z" fill={cor('peito')} />
          {/* Abdômen */}
          <rect x="40" y="58" width="20" height="34" rx="5" fill={cor('abdomen')} />
          {/* Bíceps */}
          <rect x="20" y="52" width="9" height="24" rx="4" fill={cor('biceps')} />
          <rect x="71" y="52" width="9" height="24" rx="4" fill={cor('biceps')} />
          {/* Antebraços */}
          <rect x="18" y="79" width="8" height="24" rx="4" fill={cor('antebraco')} />
          <rect x="74" y="79" width="8" height="24" rx="4" fill={cor('antebraco')} />
          {/* Quadríceps */}
          <rect x="36" y="96" width="12" height="44" rx="6" fill={cor('quadriceps')} />
          <rect x="52" y="96" width="12" height="44" rx="6" fill={cor('quadriceps')} />
          {/* Panturrilhas (frente) */}
          <rect x="37" y="144" width="10" height="36" rx="5" fill={cor('panturrilha')} />
          <rect x="53" y="144" width="10" height="36" rx="5" fill={cor('panturrilha')} />
        </svg>

        {/* Costas */}
        <svg viewBox="0 0 100 200" className={altura} aria-label="Mapa muscular costas">
          <circle cx="50" cy="18" r="10" fill="color-mix(in srgb, var(--color-text-muted) 22%, transparent)" />
          <rect x="46" y="28" width="8" height="8" rx="3" fill="color-mix(in srgb, var(--color-text-muted) 22%, transparent)" />
          {/* Ombro posterior */}
          <ellipse cx="30" cy="44" rx="9" ry="7" fill={cor('ombro')} />
          <ellipse cx="70" cy="44" rx="9" ry="7" fill={cor('ombro')} />
          {/* Costas / Dorsal */}
          <path d="M35 38 L65 38 L60 72 L40 72 Z" fill={cor('costas')} />
          {/* Lombar */}
          <rect x="41" y="74" width="18" height="16" rx="4" fill={cor('lombar')} />
          {/* Tríceps */}
          <rect x="20" y="52" width="9" height="24" rx="4" fill={cor('triceps')} />
          <rect x="71" y="52" width="9" height="24" rx="4" fill={cor('triceps')} />
          {/* Antebraços */}
          <rect x="18" y="79" width="8" height="24" rx="4" fill={cor('antebraco')} />
          <rect x="74" y="79" width="8" height="24" rx="4" fill={cor('antebraco')} />
          {/* Glúteos */}
          <ellipse cx="43" cy="100" rx="8" ry="10" fill={cor('gluteos')} />
          <ellipse cx="57" cy="100" rx="8" ry="10" fill={cor('gluteos')} />
          {/* Posteriores */}
          <rect x="36" y="112" width="12" height="30" rx="5" fill={cor('posterior')} />
          <rect x="52" y="112" width="12" height="30" rx="5" fill={cor('posterior')} />
          {/* Panturrilhas */}
          <rect x="37" y="146" width="10" height="34" rx="5" fill={cor('panturrilha')} />
          <rect x="53" y="146" width="10" height="34" rx="5" fill={cor('panturrilha')} />
        </svg>
      </div>

      {!compacto && (
        <div className="flex flex-wrap items-center justify-center gap-3 text-xs text-text-muted">
          <span className="inline-flex items-center gap-1.5">
            <span className="inline-block size-2.5 rounded-full bg-forca" />
            Principal: <strong className="text-text">{grupo || 'Não definido'}</strong>
          </span>
          {secundarios.length > 0 && (
            <span className="inline-flex items-center gap-1.5">
              <span className="inline-block size-2.5 rounded-full bg-xp" />
              Secundários: <strong className="text-text">{secundarios.join(', ')}</strong>
            </span>
          )}
        </div>
      )}
    </div>
  )
}
