import { describe, expect, it } from 'vitest'
import {
  hasFilters,
  listPath,
  listQueryString,
  noFilters,
  parseListOptions,
  sortClick,
  type ListOptions,
} from './listOptions'

const parse = (text: string) => parseListOptions(new URLSearchParams(text))

describe('parseListOptions', () => {
  it('has no sorting or filters by default', () => {
    expect(parse('')).toMatchObject({ order: 'asc', sort: undefined, status: undefined })
  })

  it('reads sorting and filters', () => {
    expect(parse('sort=rating&order=desc&status=playing&platform=2&genre=5')).toEqual({
      sort: 'rating',
      order: 'desc',
      status: 'playing',
      platform: '2',
      genre: '5',
    })
  })

  it('drops what the API would refuse', () => {
    expect(listQueryString(parse('sort=price&order=desc&status=lost&platform=pc&genre=-1'))).toBe('')
  })

  it('ignores an order without a sort', () => {
    expect(parse('order=desc').order).toBe('asc')
  })
})

describe('listQueryString', () => {
  it('is empty for the defaults', () => {
    expect(listQueryString({ order: 'asc' })).toBe('')
  })

  it('always says the order when sorting', () => {
    expect(listQueryString({ sort: 'name', order: 'asc' })).toBe('?sort=name&order=asc')
    expect(listQueryString({ order: 'asc', genre: '3', status: 'dropped' })).toBe('?status=dropped&genre=3')
  })
})

describe('sortClick', () => {
  const sorted = (order: ListOptions['order']): ListOptions => ({ sort: 'rating', order })

  it('sorts upwards by a new column', () => {
    expect(sortClick({ order: 'asc' }, 'rating')).toEqual({ sort: 'rating', order: undefined })
    expect(sortClick(sorted('desc'), 'name')).toEqual({ sort: 'name', order: undefined })
  })

  it('turns the order around on the same column', () => {
    expect(sortClick(sorted('asc'), 'rating')).toEqual({ order: 'desc' })
    expect(sortClick(sorted('desc'), 'rating')).toEqual({ order: undefined })
  })
})

describe('listPath', () => {
  it('changes only what it is given', () => {
    const params = new URLSearchParams('year=2025&status=completed')
    expect(listPath(params, { sort: 'name' })).toBe('/?year=2025&status=completed&sort=name')
    expect(listPath(params, { status: undefined })).toBe('/?year=2025')
    expect(listPath(new URLSearchParams('status=dropped'), noFilters)).toBe('/')
    expect(params.get('status')).toBe('completed') // the original is untouched
  })
})

describe('hasFilters', () => {
  it('ignores sorting', () => {
    expect(hasFilters({ sort: 'name', order: 'asc' })).toBe(false)
    expect(hasFilters({ order: 'asc', genre: '1' })).toBe(true)
  })
})
