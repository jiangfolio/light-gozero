import type { PageParams, PageResult } from '@/types/paging'
import { http } from '@/lib/http'
import { ensureReauthTicket, reauthHeaders } from '@/lib/reauth'

export function pageSecurityConfig<T = any>(params: PageParams & Record<string, any> = {}) {
  return http.get('/api/v1/config/security/page', { params }) as Promise<PageResult<T>>
}

export async function updateSecurityConfig(items: any) {
  const ticket = await ensureReauthTicket()
  return http.post(
    '/api/v1/config/security/update',
    { items },
    {
      headers: reauthHeaders(ticket),
    },
  ) as Promise<any>
}
