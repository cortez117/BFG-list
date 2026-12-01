import { queryOptions } from '@tanstack/react-query'
import { request } from './client'
import type { Genre } from './types'

export const genresQuery = queryOptions({
  queryKey: ['genres'],
  queryFn: ({ signal }) => request<Genre[]>('/api/genres', { signal }),
  // The list only changes when the database is migrated, so fetch it once.
  staleTime: Infinity,
})
