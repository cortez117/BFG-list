import { describe, expect, it } from 'vitest'
import { formatDate, formatDateTime, formatDuration, formatRating } from './format'

describe('formatDate', () => {
  it("writes a date the reader's way", () => {
    expect(formatDate('2026-01-01', 'en-US')).toBe('Jan 1, 2026')
    expect(formatDate('2026-12-31', 'en-GB')).toBe('31 Dec 2026')
  })

  it('shows a missing date as unknown', () => {
    expect(formatDate(null)).toBe('—')
  })
})

describe('formatDateTime', () => {
  it('shows the moment in the reader’s time zone', () => {
    // Newer systems put a narrow no-break space before PM; compare with a plain one.
    const text = formatDateTime('2026-09-03T21:10:00Z', 'en-US', 'Europe/Paris')

    expect(text.replace(/\s/g, ' ')).toBe('Sep 3, 2026, 11:10 PM')
  })
})

describe('formatRating', () => {
  it.each([
    [null, '—'],
    [0, '0.0'],
    [9, '9.0'],
    [8.7, '8.7'],
    [10, '10.0'],
  ])('formats %s as %s', (rating, expected) => {
    expect(formatRating(rating)).toBe(expected)
  })
})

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
