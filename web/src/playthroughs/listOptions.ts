// How the playthrough list is sorted and filtered. The choices live in the address
// (/?sort=rating&order=desc&status=completed), using the same names as the API, so
// the server does the sorting and filtering and a link can share the exact view.
import { statuses, type Status } from '../api/types'

/** The columns the API can sort by. */
export const sortFields = [
  'name',
  'platform',
  'genre',
  'started_on',
  'completed_on',
  'time_to_beat',
  'rating',
] as const
export type SortField = (typeof sortFields)[number]

export interface ListOptions {
  /** Left out, the newest entry comes first. */
  sort?: SortField
  order: 'asc' | 'desc'
  status?: Status
  /** Ids, as they appear in the address. */
  platform?: string
  genre?: string
}

/** Reads the address. The API refuses what it does not understand, so drop anything odd. */
export function parseListOptions(params: URLSearchParams): ListOptions {
  const sort = sortFields.find((field) => field === params.get('sort'))
  const status = statuses.find((value) => value === params.get('status'))
  const id = (name: string) => {
    const text = params.get(name)
    return text !== null && /^\d+$/.test(text) ? text : undefined
  }
  return {
    sort,
    order: sort && params.get('order') === 'desc' ? 'desc' : 'asc',
    status,
    platform: id('platform'),
    genre: id('genre'),
  }
}

/** The part of the API address after the path: "" or "?sort=rating&order=desc". */
export function listQueryString(options: ListOptions): string {
  const query = new URLSearchParams()
  if (options.sort) {
    query.set('sort', options.sort)
    query.set('order', options.order)
  }
  if (options.status) query.set('status', options.status)
  if (options.platform) query.set('platform', options.platform)
  if (options.genre) query.set('genre', options.genre)
  const text = query.toString()
  return text ? `?${text}` : ''
}

/** What a click on a column heading changes: sort by it, or turn its order around. */
export function sortClick(options: ListOptions, field: SortField): Changes {
  if (options.sort === field) return { order: options.order === 'asc' ? 'desc' : undefined }
  return { sort: field, order: undefined }
}

export function hasFilters(options: ListOptions): boolean {
  return Boolean(options.status || options.platform || options.genre)
}

export const noFilters: Changes = { status: undefined, platform: undefined, genre: undefined }

/** Changes to the address: a value sets a parameter and undefined removes it. */
export type Changes = Record<string, string | undefined>

/** The address of the list with some parameters changed and the rest kept. */
export function listPath(params: URLSearchParams, changes: Changes): string {
  const next = new URLSearchParams(params)
  for (const [name, value] of Object.entries(changes)) {
    if (value === undefined) next.delete(name)
    else next.set(name, value)
  }
  const text = next.toString()
  return text ? `/?${text}` : '/'
}
