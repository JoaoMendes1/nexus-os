import { api } from '../api/cliente'
import type {
  ComandoEstruturado,
  EstadoProvedoresIA,
  ReferenciaSugeridaIA,
  ResultadoExecucaoIA,
  ResultadoMemoria,
  RevisaoSemanalIA,
} from './tipos'

const base = '/api/ia'

export const ia = {
  estado: () => api<EstadoProvedoresIA>(`${base}/estado`),
  interpretarTexto: (texto: string) =>
    api<ComandoEstruturado>(`${base}/comando`, { metodo: 'POST', corpo: { texto } }),
  interpretarAudio: (audioBase64: string, mimeType: string) =>
    api<ComandoEstruturado>(`${base}/comando`, {
      metodo: 'POST',
      corpo: { audio_base64: audioBase64, mime_type: mimeType },
    }),
  executar: (comando: ComandoEstruturado) =>
    api<ResultadoExecucaoIA>(`${base}/executar`, { metodo: 'POST', corpo: comando }),
  buscarMemoria: (consulta: string, limite = 6) =>
    api<{ resultados: ResultadoMemoria[] }>(`${base}/memoria/buscar`, {
      metodo: 'POST',
      corpo: { consulta, limite },
    }).then((r) => r.resultados),
  analiseSemanal: (forcar = false) =>
    api<RevisaoSemanalIA>(`${base}/analise-semanal`, { metodo: 'POST', corpo: { forcar } }),
  sugerirReferencia: (nome: string, grupo?: string | null) =>
    api<ReferenciaSugeridaIA>(`${base}/referencia-exercicio`, {
      metodo: 'POST',
      corpo: { nome, grupo: grupo ?? '' },
    }),
}
