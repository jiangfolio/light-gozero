import type { PageResult } from '@/types/paging'

/**
 * 循环拉取分页直到取完或达上限（如下拉选项需要扁平全量列表时）。
 * 响应直接采用 Page：`{ records, total, size, current, pages }`。
 */
export async function fetchAllPages<T = any>(
  fetcher: (current: number, size: number) => Promise<PageResult<T>>,
  size = 100,
  maxPages = 50,
): Promise<T[]> {
  const all: T[] = []
  let current = 1
  while (current <= maxPages) {
    const resp = await fetcher(current, size)
    all.push(...resp.records)
    if (all.length >= resp.total || resp.records.length < size) {
      break
    }
    current += 1
  }
  return all
}
