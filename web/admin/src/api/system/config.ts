import type { PageParams, PageResult } from '@/types/paging'
import { http } from '@/lib/http'
import { ensureReauthTicket, reauthHeaders } from '@/lib/reauth'

/** 公开安全策略白名单（含空闲超时等） */
export function fetchPublicConfig() {
  return http.get('/api/v1/config/public') as Promise<any>
}

export function pageConfig<T = any>(params: PageParams & Record<string, any> = {}) {
  return http.get('/api/v1/config/page', { params }) as Promise<PageResult<T>>
}

export function getConfigDetail(params: any) {
  return http.get('/api/v1/config/detail', { params }) as Promise<any>
}

/** 批量更新配置；reauth=true 时附带二次确认票（存储安全字段等） */
export async function updateConfig(items: any, opts?: { reauth?: boolean }) {
  const headers = opts?.reauth ? reauthHeaders(await ensureReauthTicket()) : undefined
  return http.post(
    '/api/v1/config/update',
    { items },
    headers ? { headers } : undefined,
  ) as Promise<any>
}
