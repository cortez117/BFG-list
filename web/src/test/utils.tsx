import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { vi } from 'vitest'
import { App } from '../App'
import { meKey } from '../api/session'

/**
 * Renders the whole app as if the browser were at the given address. By default
 * someone is already logged in, so the pages can be tested on their own. Pass
 * `loggedIn: false` to start with the login check still to be made.
 */
export function renderApp(path = '/', { loggedIn = true } = {}) {
  // A new cache for each test, and no retries, so failures show at once.
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  if (loggedIn) queryClient.setQueryData(meKey, { id: 1, username: 'tester' })
  const user = userEvent.setup()
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return { user }
}

export function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

/** A request the app made to the fake API. */
export interface SentRequest {
  method: string
  path: string
  body: unknown
}

/**
 * A fake API for one test. Each route is written as "METHOD /path" and is given
 * the request's JSON body, if it has one, and returns a response. The returned
 * list records every request, in order.
 */
export function fakeApi(routes: Record<string, (body?: unknown) => Response>): SentRequest[] {
  const sent: SentRequest[] = []
  stubFetch().mockImplementation(async (input, init) => {
    const method = init?.method ?? 'GET'
    const path = String(input)
    const body: unknown = init?.body ? JSON.parse(String(init.body)) : undefined
    sent.push({ method, path, body })

    const route = routes[`${method} ${path}`]
    if (route) return route(body)
    return jsonResponse(apiError('not_found', `the test has no route ${method} ${path}`), 404)
  })
  return sent
}

/** The body of a failed API response. */
export function apiError(code: string, message: string) {
  return { error: { code, message } }
}

/**
 * Replaces the browser's fetch for one test, so no server is needed. Chain
 * mockImplementation calls on the result to say what it returns.
 */
export function stubFetch() {
  const fetchMock = vi.fn<typeof fetch>()
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}
