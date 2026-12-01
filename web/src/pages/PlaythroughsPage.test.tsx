import { screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { PlaythroughSummary } from '../api/types'
import { bareGame, fullGame, summary } from '../test/data'
import { apiError, fakeApi, jsonResponse, renderApp } from '../test/utils'

// Fix today's date, so "the current year" is the same whenever the tests run.
beforeEach(() => {
  vi.setSystemTime(new Date(2026, 11, 1))
})
afterEach(() => {
  vi.useRealTimers()
})

const named = (name: string) => ({ ...fullGame, name })

const library: PlaythroughSummary[] = [
  summary({ id: 1, game: named('This Year') }),
  summary({ id: 2, game: named('Over New Year'), started_on: '2024-12-20', completed_on: '2025-01-05' }),
  summary({ id: 3, game: named('Long Haul'), status: 'playing', started_on: '2025-06-01', completed_on: null }),
  summary({
    id: 4,
    game: { ...bareGame, name: 'Someday' },
    status: 'backlog',
    platform: null,
    started_on: null,
    completed_on: null,
    rating: null,
  }),
]

function showLibrary(path = '/', list = library) {
  fakeApi({ 'GET /api/playthroughs': () => jsonResponse(list) })
  return renderApp(path)
}

/** The games listed in the table, in order. */
function listedGames() {
  const rows = within(screen.getByRole('table')).getAllByRole('row').slice(1) // skip the heading
  return rows.map((row) => within(row).getAllByRole('cell')[0].textContent)
}

/** The year tabs, as they read on screen. */
function tabs() {
  const nav = screen.getByRole('navigation', { name: 'Years' })
  return within(nav).getAllByRole('link').map((link) => link.textContent)
}

const currentTab = () =>
  within(screen.getByRole('navigation', { name: 'Years' })).getByRole('link', { current: 'page' })

describe('PlaythroughsPage', () => {
  it('opens on the current year', async () => {
    showLibrary()

    await screen.findByRole('table')

    expect(currentTab()).toHaveTextContent('2026')
    expect(listedGames()).toEqual(['This Year', 'Long Haul'])
    expect(tabs()).toEqual(['2026', '2025', '2024', 'No date'])
  })

  it('shows the details of each playthrough', async () => {
    showLibrary('/', [summary({ notes_count: 3 })])

    const cells = within(await screen.findByRole('table')).getAllByRole('cell')

    expect(cells.map((cell) => cell.textContent)).toEqual([
      'Example Game',
      'PC',
      'Completed',
      'Sep 1, 2026',
      'Oct 15, 2026',
      '9.0',
      '3',
      'Edit',
    ])
  })

  it('links each game to its playthrough page', async () => {
    showLibrary('/', [summary({ id: 7 })])

    expect(await screen.findByRole('link', { name: 'Example Game' })).toHaveAttribute(
      'href',
      '/playthroughs/7',
    )
  })

  it('switches year from the tabs', async () => {
    const { user } = showLibrary()
    await screen.findByRole('table')

    await user.click(screen.getByRole('link', { name: '2025' }))

    expect(currentTab()).toHaveTextContent('2025')
    expect(listedGames()).toEqual(['Over New Year', 'Long Haul'])

    await user.click(screen.getByRole('link', { name: '2024' }))
    expect(listedGames()).toEqual(['Over New Year'])

    await user.click(screen.getByRole('link', { name: 'No date' }))
    expect(listedGames()).toEqual(['Someday'])
  })

  it('takes the year from the address', async () => {
    showLibrary('/?year=2024')

    await screen.findByRole('table')

    expect(currentTab()).toHaveTextContent('2024')
    expect(listedGames()).toEqual(['Over New Year'])
  })

  it('says when a year has nothing, and still offers the others', async () => {
    showLibrary('/', [summary({ started_on: '2020-01-01', completed_on: '2020-02-01' })])

    expect(await screen.findByText('No playthroughs in 2026.')).toBeInTheDocument()
    expect(tabs()).toEqual(['2026', '2020'])
  })

  it('invites a first playthrough when there are none', async () => {
    showLibrary('/', [])

    expect(await screen.findByText('No playthroughs yet.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Add playthrough' })).toHaveAttribute(
      'href',
      '/playthroughs/new',
    )
  })

  it('shows an error when loading fails', async () => {
    fakeApi({
      'GET /api/playthroughs': () => jsonResponse(apiError('internal', 'something went wrong'), 500),
    })

    renderApp('/')

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load your playthroughs')
  })
})
