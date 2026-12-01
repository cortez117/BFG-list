import { queryOptions } from '@tanstack/react-query'
import { request } from './client'
import type { Genre, Platform } from './types'

export const platformsQuery = queryOptions({
  queryKey: ['platforms'],
  queryFn: ({ signal }) => request<Platform[]>('/api/platforms', { signal }),
  staleTime: Infinity,
})

export const genresQuery = queryOptions({
  queryKey: ['genres'],
  queryFn: ({ signal }) => request<Genre[]>('/api/genres', { signal }),
  // The list only changes when the database is migrated, so fetch it once.
  staleTime: Infinity,
})
