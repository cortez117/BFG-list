import { queryOptions } from '@tanstack/react-query'
import { request } from './client'
import type { Game } from './types'

/**
 * How to fetch the game catalog. TanStack Query caches the result under queryKey,
 * so every component using these options shares one copy.
 */
export const gamesQuery = queryOptions({
  queryKey: ['games'],
  // The signal cancels the request if nothing is waiting for it any more.
  queryFn: ({ signal }) => request<Game[]>('/api/games', { signal }),
})
