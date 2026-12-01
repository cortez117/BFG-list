import { describe, expect, it } from 'vitest'
import { formatDuration } from './format'

describe('formatDuration', () => {
  // it.each runs one test per row, like a table-driven test in Go.
  it.each([
    [null, '—'],
    [45, '45 min'],
    [60, '1 h'],
    [2400, '40 h'],
    [2430, '40 h 30 min'],
  ])('formats %s as %s', (minutes, expected) => {
    expect(formatDuration(minutes)).toBe(expected)
  })
})
