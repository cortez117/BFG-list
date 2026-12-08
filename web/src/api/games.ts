import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'
import { jsonBody, request } from './client'
import { allPlaythroughsKey } from './playthroughs'
import type { Game, GameInput } from './types'

/**
 * How to fetch the game catalog. TanStack Query caches the result under queryKey,
 * so every component using these options shares one copy.
 */
export const gamesQuery = queryOptions({
  queryKey: ['games'],
  // The signal cancels the request if nothing is waiting for it any more.
  queryFn: ({ signal }) => request<Game[]>('/api/games', { signal }),
})

/** How to fetch one game. Its key starts like the list's, then adds the id. */
export function gameQuery(id: number) {
  return queryOptions({
    queryKey: ['games', id],
    queryFn: ({ signal }) => request<Game>(`/api/games/${id}`, { signal }),
  })
}

// A query reads data; a mutation changes it. After a change, the cache has to be
// told what is now out of date.

export function useCreateGame() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: GameInput) => request<Game>('/api/games', jsonBody('POST', input)),
    // "Invalidating" marks cached data as out of date, so it is fetched again.
    // exact leaves the single games, whose keys start the same way, alone.
    onSuccess: () => queryClient.invalidateQueries({ queryKey: gamesQuery.queryKey, exact: true }),
  })
}

export function useUpdateGame(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (changes: Partial<GameInput>) =>
      request<Game>(`/api/games/${id}`, jsonBody('PATCH', changes)),
    onSuccess: (game) => {
      // The response is the saved game, so it can go straight into the cache.
      queryClient.setQueryData(gameQuery(id).queryKey, game)
      return Promise.all([
        queryClient.invalidateQueries({ queryKey: gamesQuery.queryKey, exact: true }),
        // Playthroughs include their game, so they are out of date too.
        queryClient.invalidateQueries({ queryKey: allPlaythroughsKey }),
      ])
    },
  })
}

export function useDeleteGame(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => request<void>(`/api/games/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      // The game no longer exists, so forget it rather than fetching it again.
      queryClient.removeQueries({ queryKey: gameQuery(id).queryKey })
      // Its playthroughs were deleted with it.
      queryClient.removeQueries({ queryKey: allPlaythroughsKey })
      // IGDB searches may say we still have it. (The key is written out here because
      // igdb.ts already imports from this file.)
      queryClient.removeQueries({ queryKey: ['igdb-search'] })
      return queryClient.invalidateQueries({ queryKey: gamesQuery.queryKey, exact: true })
    },
  })
}
