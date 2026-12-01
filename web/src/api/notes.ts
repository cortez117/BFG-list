import { useMutation, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { jsonBody, request } from './client'
import { playthroughsQuery } from './playthroughs'
import type { Note, NoteInput } from './types'

// A playthrough's notes arrive inside the playthrough, and the list shows how many
// there are. So after any change to the notes, refetch every playthrough query:
// the key ['playthroughs'] matches the list and each single playthrough.
function refreshPlaythroughs(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: playthroughsQuery.queryKey })
}

export function useCreateNote(playthroughId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: NoteInput) =>
      request<Note>(`/api/playthroughs/${playthroughId}/notes`, jsonBody('POST', input)),
    onSuccess: () => refreshPlaythroughs(queryClient),
  })
}

export function useUpdateNote(playthroughId: number, noteId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (changes: Partial<NoteInput>) =>
      request<Note>(`/api/playthroughs/${playthroughId}/notes/${noteId}`, jsonBody('PATCH', changes)),
    onSuccess: () => refreshPlaythroughs(queryClient),
  })
}

export function useDeleteNote(playthroughId: number, noteId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () =>
      request<void>(`/api/playthroughs/${playthroughId}/notes/${noteId}`, { method: 'DELETE' }),
    onSuccess: () => refreshPlaythroughs(queryClient),
  })
}
