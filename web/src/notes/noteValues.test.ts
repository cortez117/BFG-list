import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  changedNoteFields,
  checkNote,
  fromLocalInputValue,
  toFormValues,
  toLocalInputValue,
  toNoteInput,
} from './noteValues'

// Paris is two hours ahead of UTC in September, and one hour ahead in winter.
beforeEach(() => {
  vi.stubEnv('TZ', 'Europe/Paris')
})

describe('local date and time', () => {
  it('converts a moment to the reader’s clock', () => {
    expect(toLocalInputValue('2026-09-03T21:10:00Z')).toBe('2026-09-03T23:10')
    expect(toLocalInputValue('2026-12-31T23:30:00Z')).toBe('2027-01-01T00:30')
  })

  it('drops the seconds, which the input cannot show', () => {
    expect(toLocalInputValue('2026-09-03T21:10:59.123456Z')).toBe('2026-09-03T23:10')
  })

  it('converts the reader’s clock back to a moment', () => {
    expect(fromLocalInputValue('2026-09-03T23:10')).toBe('2026-09-03T21:10:00.000Z')
    expect(fromLocalInputValue('2026-01-15T08:00')).toBe('2026-01-15T07:00:00.000Z')
  })
})

describe('toNoteInput', () => {
  it('leaves the date out when it is blank, so the API uses now', () => {
    expect(toNoteInput({ body: '  A note  ', notedAt: '' })).toEqual({ body: 'A note' })
  })

  it('sends a chosen date as a moment', () => {
    expect(toNoteInput({ body: 'A note', notedAt: '2026-09-03T23:10' })).toEqual({
      body: 'A note',
      noted_at: '2026-09-03T21:10:00.000Z',
    })
  })
})

describe('changedNoteFields', () => {
  const note = { id: 1, noted_at: '2026-09-03T21:10:42.5Z', body: 'Original' }
  const initial = toFormValues(note)

  it('sends nothing when nothing changed, so the seconds are kept', () => {
    expect(changedNoteFields(initial, { ...initial })).toEqual({})
    expect(changedNoteFields(initial, { ...initial, body: 'Original  ' })).toEqual({})
  })

  it('sends only the body when only the body changed', () => {
    expect(changedNoteFields(initial, { ...initial, body: ' Better ' })).toEqual({ body: 'Better' })
  })

  it('sends only the date when only the date changed', () => {
    expect(changedNoteFields(initial, { ...initial, notedAt: '2026-09-04T10:00' })).toEqual({
      noted_at: '2026-09-04T08:00:00.000Z',
    })
  })
})

describe('checkNote', () => {
  it('needs text, and a date only for an existing note', () => {
    expect(checkNote({ body: 'Hello', notedAt: '' }, false)).toEqual({})
    expect(Object.keys(checkNote({ body: '  ', notedAt: '' }, false))).toEqual(['body'])
    expect(Object.keys(checkNote({ body: 'Hello', notedAt: '' }, true))).toEqual(['notedAt'])
    expect(Object.keys(checkNote({ body: 'Hello', notedAt: '1900-01-01T10:00' }, true))).toEqual([
      'notedAt',
    ])
  })
})
