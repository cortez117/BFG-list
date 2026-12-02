import { describe, expect, it } from 'vitest'
import type { Status } from '../api/types'
import { latestTab, parseTab, tabPath, yearsOf, yearTabs } from './years'

const run = (started_on: string | null, completed_on: string | null, status: Status = 'completed') => ({
  status,
  started_on,
  completed_on,
})

describe('yearsOf', () => {
  it.each([
    ['one year', run('2026-02-01', '2026-03-01'), [2026]],
    ['over New Year', run('2025-12-20', '2026-01-05'), [2025, 2026]],
    ['over several years', run('2023-06-01', '2025-06-01'), [2023, 2024, 2025]],
    ['on New Year’s Day', run('2026-01-01', '2026-01-01'), [2026]],
    ['still playing', run('2024-05-01', null, 'playing'), [2024, 2025, 2026]],
    ['playing with a finish date', run('2024-05-01', '2024-06-01', 'playing'), [2024]],
    ['starting in the future', run('2027-05-01', null, 'playing'), [2027]],
    ['only a start date', run('2024-05-01', null, 'dropped'), [2024]],
    ['only a completion date', run(null, '2023-05-01'), [2023]],
    ['no dates', run(null, null, 'backlog'), []],
    ['playing with no dates', run(null, null, 'playing'), []],
  ])('handles a playthrough %s', (_, playthrough, expected) => {
    expect(yearsOf(playthrough, 2026)).toEqual(expected)
  })
})

describe('yearTabs', () => {
  const list = [run('2023-12-01', '2024-01-01'), run('2021-01-01', null, 'dropped')]

  it('lists newest first, always with the current year', () => {
    expect(yearTabs(list, 2026, 2026)).toEqual([2026, 2024, 2023, 2021])
  })

  it('adds No date only when something has no dates', () => {
    expect(yearTabs([...list, run(null, null)], 2026, 2026)).toEqual([2026, 2024, 2023, 2021, 'none'])
  })

  it('keeps the selected tab, even when it is empty', () => {
    expect(yearTabs([], 2019, 2026)).toEqual([2026, 2019])
    expect(yearTabs([], 'none', 2026)).toEqual([2026, 'none'])
  })
})

describe('tabs and addresses', () => {
  it.each([
    [null, 2026],
    ['2024', 2024],
    ['none', 'none'],
    ['', 2026],
    ['last', 2026],
    ['24', 2026],
  ])('reads ?year=%s as %s', (text, expected) => {
    expect(parseTab(text, 2026)).toBe(expected)
  })

  it('writes the address of a tab', () => {
    expect(tabPath(2026, 2026)).toBe('/')
    expect(tabPath(2024, 2026)).toBe('/?year=2024')
    expect(tabPath('none', 2026)).toBe('/?year=none')
  })

  it('finds the latest tab for a playthrough', () => {
    expect(latestTab(run('2023-12-01', '2024-01-01'), 2026)).toBe(2024)
    expect(latestTab(run(null, null), 2026)).toBe('none')
  })
})
