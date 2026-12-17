import type { PageParams, PageResult } from '@/types/paging'
import { http } from '@/lib/http'

export function createOrg(data: any) {
  return http.post('/api/v1/org/create', data) as Promise<any>
}

export function updateOrg(data: any) {
  return http.post('/api/v1/org/update', data) as Promise<any>
}

export function deleteOrg(ids: any) {
  return http.post('/api/v1/org/delete', { ids }) as Promise<any>
}

export function getOrgDetail(id: any) {
  return http.get('/api/v1/org/detail', { params: { id } }) as Promise<any>
}

export function pageOrg<T = any>(params: PageParams & Record<string, any> = {}) {
  return http.get('/api/v1/org/page', { params }) as Promise<PageResult<T>>
}

export function treeOrg(params?: any) {
  return http.get('/api/v1/org/tree', { params }) as Promise<any>
}
