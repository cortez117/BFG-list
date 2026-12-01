import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'
import { jsonBody, request } from './client'
import { listQueryString, type ListOptions } from '../playthroughs/listOptions'
import type { PlaythroughDetail, PlaythroughInput, PlaythroughSummary } from './types'

/** Starts the key of everything about playthroughs, so one call can refresh or drop it all. */
export const allPlaythroughsKey = ['playthroughs']
/** Starts the key of every list, whatever its sorting and filters. */
const playthroughListsKey = [...allPlaythroughsKey, 'list']

/**
 * The playthroughs, sorted and filtered by the server. The options are part of the
 * key, so each combination is cached on its own. The page sorts them into years.
 */
export function playthroughsQuery(options: ListOptions) {
  return queryOptions({
    queryKey: [...playthroughListsKey, options],
    queryFn: ({ signal }) =>
      request<PlaythroughSummary[]>(`/api/playthroughs${listQueryString(options)}`, { signal }),
  })
}

export function playthroughQuery(id: number) {
  return queryOptions({
    queryKey: ['playthroughs', id],
    queryFn: ({ signal }) => request<PlaythroughDetail>(`/api/playthroughs/${id}`, { signal }),
  })
}

export function useCreatePlaythrough() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: PlaythroughInput) =>
      request<PlaythroughDetail>('/api/playthroughs', jsonBody('POST', input)),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: playthroughListsKey }),
  })
}

export function useUpdatePlaythrough(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (changes: Partial<PlaythroughInput>) =>
      request<PlaythroughDetail>(`/api/playthroughs/${id}`, jsonBody('PATCH', changes)),
    onSuccess: (playthrough) => {
      queryClient.setQueryData(playthroughQuery(id).queryKey, playthrough)
      return queryClient.invalidateQueries({ queryKey: playthroughListsKey })
    },
  })
}

export function useDeletePlaythrough(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => request<void>(`/api/playthroughs/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: playthroughQuery(id).queryKey })
      return queryClient.invalidateQueries({ queryKey: playthroughListsKey })
    },
  })
}
