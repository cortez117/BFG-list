import { screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { Stats } from '../api/types'
import { genres } from '../test/data'
import { fakeApi, jsonResponse, renderApp } from '../test/utils'

const nothing: Stats = {
  completed: { total: 0, by_year: [], undated: 0 },
  ratings: { average: null, count: 0 },
  time_played: { total: { minutes: 0, estimated_minutes: 0 }, uncounted_completed: 0, by_genre: [] },
}

const some: Stats = {
  completed: {
    total: 4,
    by_year: [
      { year: 2023, count: 1 },
      { year: 2025, count: 2 },
    ],
    undated: 1,
  },
  ratings: { average: 7.85, count: 1 },
  time_played: {
    total: { minutes: 750, estimated_minutes: 600 },
    uncounted_completed: 2,
    by_genre: [
      { genre: genres[2], minutes: 700, estimated_minutes: 600 },
      { genre: null, minutes: 50, estimated_minutes: 0 },
    ],
  },
}

function show(stats: Stats) {
  fakeApi({ 'GET /api/stats': () => jsonResponse(stats) })
  return renderApp('/stats')
}

/** The text of each row of the table with this caption. */
function rows(caption: string) {
  const table = screen.getByRole('table', { name: caption })
  return within(table)
    .getAllByRole('row')
    .map((row) => row.textContent)
}

describe('StatsPage', () => {
  it('shows the headline figures', async () => {
    show(some)

    expect(await screen.findByText('From 1 rating')).toBeInTheDocument()
    const figures = screen.getAllByRole('definition').map((element) => element.textContent)
    expect(figures).toEqual([
      '4',
      'Replays count again',
      '7.8',
      'From 1 rating',
      '12 h 30 min',
      '10 h of it estimated',
    ])
  })

  it('charts completions by year, including the empty year between', async () => {
    show(some)

    await screen.findByRole('heading', { name: 'Completed per year' })

    expect(rows('Playthroughs completed in each year')).toEqual(['20231', '20240', '20252'])
    expect(screen.getByText('Not shown: 1 completed with no completion date.')).toBeInTheDocument()
  })

  it('charts time by genre, saying how much is estimated', async () => {
    show(some)

    await screen.findByRole('heading', { name: 'Time played by genre' })

    expect(rows('Time played in each genre')).toEqual([
      'Puzzle11 h 40 min (10 h estimated)',
      'No genre50 min',
    ])
    expect(screen.getByText(/Not counted: 2 completed/)).toBeInTheDocument()
  })

  it('explains what is needed when there is nothing to count', async () => {
    show(nothing)

    expect(await screen.findByText(/Nothing to count yet/)).toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('shows what it can when only some figures exist', async () => {
    show({ ...nothing, ratings: { average: 9, count: 2 } })

    expect(await screen.findByText('From 2 ratings')).toBeInTheDocument()
    expect(screen.getByText('No completion dates yet.')).toBeInTheDocument()
    expect(screen.getByText('No time to show yet.')).toBeInTheDocument()
  })

  it('is linked from the header', async () => {
    fakeApi({
      'GET /api/playthroughs': () => jsonResponse([]),
      'GET /api/stats': () => jsonResponse(nothing),
    })
    const { user } = renderApp('/')

    await user.click(screen.getByRole('link', { name: 'Stats' }))

    expect(screen.getByRole('heading', { name: 'Stats' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Stats' })).toHaveAttribute('aria-current', 'page')
  })
})
