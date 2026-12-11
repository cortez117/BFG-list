import { describe, expect, it } from 'vitest'
import { changedFields } from '../changedFields'
import { bareGame, fullGame } from '../test/data'
import { checkGame, toFormValues, toGameInput } from './formValues'

const blank = toFormValues()

describe('toFormValues and toGameInput', () => {
  it('starts a new game with blank inputs', () => {
    expect(blank).toEqual({
      name: '',
      releaseYear: '',
      coverUrl: '',
      hours: '',
      minutes: '',
      genreIds: [],
    })
  })

  it('splits time to beat into hours and minutes, and joins it again', () => {
    const values = toFormValues(fullGame)

    expect(values.hours).toBe('40')
    expect(values.minutes).toBe('30')
    expect(toGameInput(values).time_to_beat_minutes).toBe(2430)
  })

  it('sends null for anything left empty', () => {
    expect(toGameInput(toFormValues(bareGame))).toEqual({
      name: 'Mystery Game',
      release_year: null,
      cover_url: null,
      time_to_beat_minutes: null,
      genre_ids: [],
    })
  })

  it.each([
    ['2', '', 120],
    ['', '45', 45],
    ['1', '5', 65],
  ])('reads %s hours and %s minutes as %s minutes', (hours, minutes, expected) => {
    expect(toGameInput({ ...blank, hours, minutes }).time_to_beat_minutes).toBe(expected)
  })

  it('trims text and sorts genres', () => {
    const input = toGameInput({ ...blank, name: '  Name ', coverUrl: '  ', genreIds: [12, 1] })

    expect(input).toMatchObject({ name: 'Name', cover_url: null, genre_ids: [1, 12] })
  })
})

describe('changedFields', () => {
  const before = toGameInput(toFormValues(fullGame))

  it('is empty when nothing changed', () => {
    expect(changedFields(before, { ...before, genre_ids: [1, 12] })).toEqual({})
  })

  it('has only what changed, including cleared values', () => {
    const after = { ...before, name: 'Renamed', release_year: null, genre_ids: [1] }

    expect(changedFields(before, after)).toEqual({
      name: 'Renamed',
      release_year: null,
      genre_ids: [1],
    })
  })
})

describe('checkGame', () => {
  const good = { ...toFormValues(), name: 'Example' }

  it('accepts a name alone, and a full set of values', () => {
    expect(checkGame(good)).toEqual({})
    expect(
      checkGame({ ...good, releaseYear: '2025', coverUrl: 'https://example.com/a.jpg', minutes: '5' }),
    ).toEqual({})
  })

  it.each([
    ['name', { name: '  ' }],
    ['releaseYear', { releaseYear: '1949' }],
    ['releaseYear', { releaseYear: '2020.5' }],
    ['coverUrl', { coverUrl: 'ftp://example.com/a.jpg' }],
    ['coverUrl', { coverUrl: 'a picture' }],
    ['hours', { hours: '1.5' }],
    ['hours', { hours: '0', minutes: '0' }],
    ['hours', { hours: '20000' }],
    ['minutes', { minutes: '60' }],
  ])('rejects a bad %s: %o', (field, change) => {
    expect(Object.keys(checkGame({ ...good, ...change }))).toEqual([field])
  })
})
