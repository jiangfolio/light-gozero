import type { PageParams, PageResult } from '@/types/paging'
import { http } from '@/lib/http'
import { ensureReauthTicket, reauthHeaders } from '@/lib/reauth'

export function fetchSessionStats() {
  return http.get('/api/v1/session/stats') as Promise<any>
}

export function pageSession<T = any>(params: PageParams & Record<string, any> = {}) {
  return http.get('/api/v1/session/page', { params }) as Promise<PageResult<T>>
}

export function listSessionTokens(params: { realm: string; user_id: string }) {
  return http.get('/api/v1/session/tokens', { params }) as Promise<any>
}

export async function kickSession(data: { realm: string; user_id: string; token_id?: string }) {
  const ticket = await ensureReauthTicket()
  return http.post('/api/v1/session/kick', data, {
    headers: reauthHeaders(ticket),
  }) as Promise<any>
}
