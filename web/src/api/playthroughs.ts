import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'
import { jsonBody, request } from './client'
import type { PlaythroughDetail, PlaythroughInput, PlaythroughSummary } from './types'

/** Every playthrough. The page sorts them into years itself. */
export const playthroughsQuery = queryOptions({
  queryKey: ['playthroughs'],
  queryFn: ({ signal }) => request<PlaythroughSummary[]>('/api/playthroughs', { signal }),
})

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
      queryClient.invalidateQueries({ queryKey: playthroughsQuery.queryKey, exact: true }),
  })
}

export function useUpdatePlaythrough(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (changes: Partial<PlaythroughInput>) =>
      request<PlaythroughDetail>(`/api/playthroughs/${id}`, jsonBody('PATCH', changes)),
    onSuccess: (playthrough) => {
      queryClient.setQueryData(playthroughQuery(id).queryKey, playthrough)
      return queryClient.invalidateQueries({ queryKey: playthroughsQuery.queryKey, exact: true })
    },
  })
}

export function useDeletePlaythrough(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => request<void>(`/api/playthroughs/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: playthroughQuery(id).queryKey })
      return queryClient.invalidateQueries({ queryKey: playthroughsQuery.queryKey, exact: true })
    },
  })
}
