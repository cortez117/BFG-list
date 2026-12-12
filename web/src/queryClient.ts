import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query'
import { ApiError } from './api/client'
import { meKey, setLoggedInUser } from './api/session'

/**
 * Whether to try a failed fetch again. A 4xx status means the request itself is
 * wrong, so repeating it cannot help. Anything else gets one more try.
 */
export function shouldRetry(failureCount: number, error: Error): boolean {
  const requestWasWrong = error instanceof ApiError && error.status >= 400 && error.status < 500
  return !requestWasWrong && failureCount < 1
}

/** The cache that holds everything fetched from the API. */
export function createQueryClient(): QueryClient {
  // When any call comes back 401 the session has ended (it expired, or was ended
  // elsewhere). Forget the user, and the app sends them to the login page. The
  // "me" query itself is left out: for it a 401 is the normal "nobody".
  const onError = (error: Error, queryKey?: readonly unknown[]) => {
    if (error instanceof ApiError && error.status === 401 && queryKey?.[0] !== meKey[0]) {
      setLoggedInUser(queryClient, null)
    }
  }
  const queryClient: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError: (error, query) => onError(error, query.queryKey) }),
    mutationCache: new MutationCache({
      // A wrong password is a 401 too, but there nobody was logged in anyway.
      onError: (error, _variables, _context, mutation) => onError(error, mutation.options.mutationKey),
    }),
    defaultOptions: { queries: { retry: shouldRetry } },
  })
  return queryClient
}
