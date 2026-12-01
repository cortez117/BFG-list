import { describe, expect, it } from 'vitest'
import { detail } from '../test/data'
import { toFormValues, toPlaythroughInput } from './formValues'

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
    })
  })

  it('treats a rating of 0 as a rating', () => {
    expect(toFormValues(detail({ rating: 0 })).rating).toBe('0')
    expect(toPlaythroughInput({ ...toFormValues(), rating: '0' }).rating).toBe(0)
  })
})
