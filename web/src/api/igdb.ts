import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'
import { jsonBody, request } from './client'
import { gameQuery, gamesQuery } from './games'
import { genresQuery } from './lookups'
import type { Game, IgdbResult } from './types'

/** Starts the key of every search, so they can all be dropped at once. */
export const igdbSearchesKey = ['igdb-search']

export function igdbSearchQuery(text: string) {
  return queryOptions({
    queryKey: [...igdbSearchesKey, text],
    queryFn: ({ signal }) =>
      request<IgdbResult[]>(`/api/games/search?${new URLSearchParams({ q: text })}`, { signal }),
    // Nothing to search for until something has been typed.
    enabled: text !== '',
    // Say at once that IGDB is unavailable; the person can try again themselves.
    retry: false,
  })
}

/** Adds an IGDB game to the catalog, or returns the copy that is already there. */
export function useImportGame() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (igdbId: number) =>
      request<Game>('/api/games', jsonBody('POST', { igdb_id: igdbId })),
    onSuccess: (game) => {
      queryClient.setQueryData(gameQuery(game.id).queryKey, game)
      // Put it in the list straight away, so that a dropdown can select it now.
      queryClient.setQueryData(gamesQuery.queryKey, (games) =>
        games && !games.some((g) => g.id === game.id) ? [...games, game] : games,
      )
      return Promise.all([
        queryClient.invalidateQueries({ queryKey: gamesQuery.queryKey, exact: true }),
        // An import can bring a genre we did not have.
        queryClient.invalidateQueries({ queryKey: genresQuery.queryKey }),
        // Search results say which games we have, and that has changed.
        queryClient.invalidateQueries({ queryKey: igdbSearchesKey }),
      ])
    },
  })
}
