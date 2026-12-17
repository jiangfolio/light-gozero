import type { PageParams, PageResult } from '@/types/paging'
import { http } from '@/lib/http'

export function createBizUser(data: any) {
  return http.post('/api/v1/biz/user/create', data) as Promise<any>
}

export function updateBizUser(data: any) {
  return http.post('/api/v1/biz/user/update', data) as Promise<any>
}

export function unlockBizUser(id: any) {
  return http.post('/api/v1/biz/user/unlock', { id }) as Promise<any>
}

export function deleteBizUser(ids: any) {
  return http.post('/api/v1/biz/user/delete', { ids }) as Promise<any>
}

export function getBizUserDetail(id: any) {
  return http.get('/api/v1/biz/user/detail', { params: { id } }) as Promise<any>
}

export function pageBizUser<T = any>(params: PageParams & Record<string, any> = {}) {
  return http.get('/api/v1/biz/user/page', { params }) as Promise<PageResult<T>>
}
