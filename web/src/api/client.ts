/** Any failed API call. The message is written to be shown to the user. */
export class ApiError extends Error {
  /** The HTTP status, or 0 if the server was never reached. */
  readonly status: number
  /** The API's error code, such as "not_found". */
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

/** The one error format of the API. */
interface ErrorBody {
  error: { code: string; message: string }
}

/** The request options for sending a value as JSON. */
export function jsonBody(method: 'POST' | 'PATCH', value: unknown): RequestInit {
  return {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(value),
  }
}

// A "type guard": if it returns true, TypeScript treats the value as ErrorBody.
function isErrorBody(body: unknown): body is ErrorBody {
  const error = (body as Partial<ErrorBody> | null)?.error
  return typeof error?.code === 'string' && typeof error.message === 'string'
}

/**
 * Calls the API and returns the parsed JSON. Every failure becomes an ApiError.
 *
 * T is what the caller expects back. It is a promise to the compiler only: the
 * response is not checked against it.
 */
export async function request<T>(path: string, options?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, options)
  } catch (cause) {
    // A cancelled request is not a failure, so pass that on unchanged.
    if (options?.signal?.aborted) throw cause
    throw new ApiError(0, 'network', 'Could not reach the server.')
  }

  // 204 means success with nothing to read.
  if (response.status === 204) return undefined as T

  // fetch only fails when there is no response at all, so check the status here.
  const body: unknown = await response.json().catch(() => null)
  if (response.ok && body !== null) return body as T

  if (isErrorBody(body)) {
    throw new ApiError(response.status, body.error.code, body.error.message)
  }
  // For example the dev server's own error page when tracker-service is down.
  throw new ApiError(
    response.status,
    'unknown',
    `The server could not handle the request (HTTP ${response.status}).`,
  )
}
