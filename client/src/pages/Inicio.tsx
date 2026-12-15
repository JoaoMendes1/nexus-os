import { ClipboardList, Dumbbell } from 'lucide-react'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { EstadoVazio } from '../components/ui/EstadoVazio'

// Atributos ativos. Cada módulo novo acrescenta o seu quando entrar em uso (docs/ROADMAP.md).
const ATRIBUTOS = [{ nome: 'Força', origem: 'Academia', cor: 'bg-forca' }]

export function Inicio() {
  return (
    <>
      <CabecalhoPagina titulo="Início" />
      <div className="grid gap-4 lg:grid-cols-3">
        <div className="lg:col-span-2">
          <Cartao titulo="Treino do dia">
            <EstadoVazio
              Icone={ClipboardList}
              titulo="Nenhum plano de treino ainda"
              texto="O próximo treino aparece aqui, pela sequência do plano, assim que o PPL for cadastrado."
            />
          </Cartao>
        </div>
        <div className="flex flex-col gap-4">
          <Cartao titulo="Personagem">
            <p className="font-display text-4xl font-bold">
              Nível <span className="numero text-xp">1</span>
            </p>
            <p className="mt-1 text-sm text-text-muted">
              <span className="numero">0</span> XP. O XP começa a contar com o primeiro treino registrado.
            </p>
          </Cartao>
          <Cartao titulo="Atributos">
            <ul className="flex flex-col gap-3">
              {ATRIBUTOS.map((a) => (
                <li key={a.nome} className="flex items-center gap-3">
                  <span aria-hidden="true" className={`flex size-9 items-center justify-center rounded-xl text-bg ${a.cor}`}>
                    <Dumbbell className="size-5" />
                  </span>
                  <span className="flex-1">
                    <span className="block font-semibold">{a.nome}</span>
                    <span className="block text-sm text-text-muted">{a.origem}</span>
                  </span>
                  <span className="numero text-sm text-text-muted">Nv 1</span>
                </li>
              ))}
            </ul>
          </Cartao>
        </div>
      </div>
    </>
  )
}
