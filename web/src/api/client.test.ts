import { describe, expect, it } from 'vitest'
import { shouldRetry } from '../queryClient'
import { jsonResponse, stubFetch } from '../test/utils'
import { ApiError, request } from './client'

describe('request', () => {
  it('returns the parsed JSON', async () => {
    stubFetch().mockImplementation(async () => jsonResponse({ id: 1 }))

    await expect(request('/api/games/1')).resolves.toEqual({ id: 1 })
  })

  it('returns nothing for 204', async () => {
    stubFetch().mockImplementation(async () => new Response(null, { status: 204 }))

    await expect(request('/api/games/1', { method: 'DELETE' })).resolves.toBeUndefined()
  })

  it("passes on the API's error code and message", async () => {
    const body = { error: { code: 'not_found', message: 'game 9 not found' } }
    stubFetch().mockImplementation(async () => jsonResponse(body, 404))

    await expect(request('/api/games/9')).rejects.toMatchObject({
      status: 404,
      code: 'not_found',
      message: 'game 9 not found',
    })
  })

  it.each([
    ['an error that is not JSON', new Response('Bad gateway', { status: 502 })],
    ['JSON that is not the error format', jsonResponse({ oops: true }, 502)],
    ['a success that is not JSON', new Response('<html>', { status: 200 })],
  ])('copes with %s', async (_, response) => {
    stubFetch().mockImplementation(async () => response)

    await expect(request('/api/games')).rejects.toMatchObject({
      status: response.status,
      code: 'unknown',
    })
  })

  it('reports when the server cannot be reached', async () => {
    stubFetch().mockRejectedValue(new TypeError('Failed to fetch'))

    await expect(request('/api/games')).rejects.toMatchObject({ status: 0, code: 'network' })
  })

  it('leaves a cancelled request as it is', async () => {
    const abort = new DOMException('cancelled', 'AbortError')
    stubFetch().mockRejectedValue(abort)

    await expect(request('/api/games', { signal: AbortSignal.abort() })).rejects.toBe(abort)
  })
})

describe('shouldRetry', () => {
  const failure = (status: number) => new ApiError(status, 'code', 'message')

  it('tries a server or network failure once more', () => {
    expect(shouldRetry(0, failure(500))).toBe(true)
    expect(shouldRetry(0, failure(0))).toBe(true)
    expect(shouldRetry(1, failure(500))).toBe(false)
  })

  it('does not repeat a request that was wrong', () => {
    expect(shouldRetry(0, failure(400))).toBe(false)
    expect(shouldRetry(0, failure(404))).toBe(false)
  })
})
