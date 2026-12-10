import { describe, expect, it } from 'vitest'
import { detail } from '../test/data'
import { checkPlaythrough, toFormValues, toPlaythroughInput } from './formValues'

describe('playthrough form values', () => {
  it('starts a new playthrough as backlog', () => {
    expect(toFormValues()).toMatchObject({ gameId: '', status: 'backlog', rating: '' })
  })

  it('keeps a playthrough the same through the form', () => {
    expect(toPlaythroughInput(toFormValues(detail()))).toEqual({
      game_id: 1,
      platform_id: 1,
      status: 'completed',
      started_on: '2026-09-01',
      completed_on: '2026-10-15',
      rating: 9,
      final_thoughts: 'Great.',
      minutes_played: null,
    })
  })

  it('sends null for anything left empty', () => {
    const input = toPlaythroughInput({ ...toFormValues(), gameId: '2', finalThoughts: '  ' })

    expect(input).toEqual({
      game_id: 2,
      platform_id: null,
      status: 'backlog',
      started_on: null,
      completed_on: null,
      rating: null,
      final_thoughts: null,
      minutes_played: null,
    })
  })

  it('turns the time played into hours and minutes, and back', () => {
    const values = toFormValues(detail({ minutes_played: 754 }))

    expect(values).toMatchObject({ playedHours: '12', playedMinutes: '34' })
    expect(toPlaythroughInput(values).minutes_played).toBe(754)
  })

  it('treats a rating of 0 as a rating', () => {
    expect(toFormValues(detail({ rating: 0 })).rating).toBe('0')
    expect(toPlaythroughInput({ ...toFormValues(), rating: '0' }).rating).toBe(0)
  })
})

describe('checkPlaythrough', () => {
  const good = { ...toFormValues(), gameId: '1' }

  it('accepts a game alone, and finishing on the day of starting', () => {
    expect(checkPlaythrough(good)).toEqual({})
    expect(
      checkPlaythrough({ ...good, startedOn: '2026-09-01', completedOn: '2026-09-01', rating: '8.3' }),
    ).toEqual({})
  })

  it.each([
    ['gameId', { gameId: '' }],
    ['startedOn', { startedOn: '1949-12-31' }],
    ['completedOn', { completedOn: '20250-01-01' }],
    ['completedOn', { startedOn: '2026-09-02', completedOn: '2026-09-01' }],
    ['rating', { rating: '10.5' }],
    ['rating', { rating: '-1' }],
    ['rating', { rating: '8.55' }],
    ['playedHours', { playedHours: '0' }],
    ['playedMinutes', { playedMinutes: '75' }],
  ])('rejects a bad %s: %o', (field, change) => {
    expect(Object.keys(checkPlaythrough({ ...good, ...change }))).toEqual([field])
  })
})
