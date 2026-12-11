import { queryOptions } from '@tanstack/react-query'
import { request } from './client'
import type { Stats } from './types'

// Nothing needs to mark this out of date after a change: cached data is shown at
// once and fetched again whenever the stats page opens.
export const statsQuery = queryOptions({
  queryKey: ['stats'],
  queryFn: ({ signal }) => request<Stats>('/api/stats', { signal }),
})
