import { QueryClient } from '@tanstack/react-query'
import { ApiError } from './api/client'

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
  return new QueryClient({
    defaultOptions: { queries: { retry: shouldRetry } },
  })
}
