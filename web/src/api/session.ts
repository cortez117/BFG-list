import { queryOptions, useMutation, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { ApiError, jsonBody, request } from './client'
import type { Credentials, User } from './types'

/** The key of "who is logged in" in the cache. */
export const meKey = ['me'] as const

/**
 * Who is logged in: a user, or null if nobody is. Being logged out is an
 * ordinary answer here, not a failure, so a 401 becomes null.
 */
export const meQuery = queryOptions({
  queryKey: meKey,
  queryFn: async ({ signal }) => {
    try {
      return await request<User>('/api/users/me', { signal })
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) return null
      throw error
    }
  },
  // Only a login, a logout or a 401 from the API changes the answer, and each of
  // those sets it directly, so there is no need to ask again.
  staleTime: Infinity,
})

/**
 * Records who is logged in (or nobody, with null) and throws away every other
 * cached answer. Those answers belong to the previous user, so they must not be
 * shown to the next one.
 */
export function setLoggedInUser(queryClient: QueryClient, user: User | null) {
  queryClient.removeQueries({ predicate: (query) => query.queryKey[0] !== meKey[0] })
  queryClient.setQueryData(meKey, user)
}

export function useSignUp() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (credentials: Credentials) =>
      request<User>('/api/users', jsonBody('POST', credentials)),
    onSuccess: (user) => setLoggedInUser(queryClient, user),
  })
}

export function useLogIn() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (credentials: Credentials) =>
      request<User>('/api/session', jsonBody('POST', credentials)),
    onSuccess: (user) => setLoggedInUser(queryClient, user),
  })
}

export function useLogOut() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => request<void>('/api/session', { method: 'DELETE' }),
    onSuccess: () => setLoggedInUser(queryClient, null),
  })
}
