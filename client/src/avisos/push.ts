import { api } from '../api/cliente'

// Avisos no celular (Web Push). O navegador guarda uma inscrição por aparelho; o servidor
// guarda a cópia que usa para mandar a mensagem (ver internal/avisos).

export type Avisos = { chave_publica: string; hora: string; aparelhos: number }

const base = '/api/avisos'

export const avisos = {
  ver: () => api<Avisos>(base),
  mudarHora: (hora: string) => api<Avisos>(base, { metodo: 'PUT', corpo: { hora } }),
  testar: () => api<void>(`${base}/teste`, { metodo: 'POST' }),
}

// 'instalar': no iPhone, só o app adicionado à tela de início recebe avisos.
export type Suporte = 'ok' | 'instalar' | 'sem-suporte'

export function suporteAvisos(): Suporte {
  if ('serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window) return 'ok'
  return /iphone|ipad/i.test(navigator.userAgent) ? 'instalar' : 'sem-suporte'
}

async function inscricaoAtual(): Promise<PushSubscription | null> {
  const registro = await navigator.serviceWorker.getRegistration()
  return (await registro?.pushManager.getSubscription()) ?? null
}

export async function avisosLigadosAqui(): Promise<boolean> {
  return Notification.permission === 'granted' && (await inscricaoAtual()) !== null
}

// Problema com frase pronta para a tela.
export class ErroAvisos extends Error {}

// Precisa ser chamada por um toque do usuário: o navegador só pede a permissão assim.
export async function ligarAvisos(chavePublica: string): Promise<Avisos> {
  if ((await Notification.requestPermission()) !== 'granted') {
    throw new ErroAvisos('O navegador está bloqueando os avisos. Libere as notificações deste site nas configurações dele e tente de novo.')
  }
  const registro = await navigator.serviceWorker.ready
  // Uma inscrição antiga pode ter sido feita com outra chave do servidor; começa do zero.
  await (await registro.pushManager.getSubscription())?.unsubscribe()
  const inscricao = await registro.pushManager
    .subscribe({ userVisibleOnly: true, applicationServerKey: chavePublica })
    .catch(() => {
      throw new ErroAvisos('O navegador não conseguiu se inscrever para receber avisos. Confira a conexão e tente de novo.')
    })
  const { endpoint, keys } = inscricao.toJSON()
  try {
    return await api<Avisos>(`${base}/aparelhos`, {
      metodo: 'POST',
      corpo: { endereco: endpoint, p256dh: keys?.p256dh, auth: keys?.auth },
    })
  } catch (e) {
    // Sem a cópia no servidor, a inscrição não serve: a tela diria "ligado" sem avisar nunca.
    await inscricao.unsubscribe()
    throw e
  }
}

export async function desligarAvisos(): Promise<void> {
  const inscricao = await inscricaoAtual()
  if (!inscricao) return
  await api<Avisos>(`${base}/aparelhos/remover`, { metodo: 'POST', corpo: { endereco: inscricao.endpoint } })
  await inscricao.unsubscribe()
}
