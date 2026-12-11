import { screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { PlaythroughSummary } from '../api/types'
import { bareGame, fullGame, genres, platforms, summary } from '../test/data'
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
  fakeApi({
    'GET /api/playthroughs': () => jsonResponse(list),
    'GET /api/platforms': () => jsonResponse(platforms),
    'GET /api/genres': () => jsonResponse(genres),
  })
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
      'Adventure, Puzzle',
      'Completed',
      'Sep 1, 2026',
      'Oct 15, 2026',
      '40 h 30 min',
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

    expect(await screen.findByText('No playthroughs in 2026. Choose another year above.')).toBeInTheDocument()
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

describe('sorting and filtering', () => {
  const pc = platforms[1] // id 1
  const puzzle = genres[2] // id 12

  /** A fake server for the list: each key is the query string it answers. */
  function serve(answers: Record<string, PlaythroughSummary[]>) {
    return fakeApi({
      ...Object.fromEntries(
        Object.entries(answers).map(([query, list]) => [
          `GET /api/playthroughs${query}`,
          () => jsonResponse(list),
        ]),
      ),
      'GET /api/platforms': () => jsonResponse(platforms),
      'GET /api/genres': () => jsonResponse(genres),
    })
  }
  /** The list requests the page made, in order. */
  const listRequests = (sent: { path: string }[]) =>
    sent.map((request) => request.path).filter((path) => path.startsWith('/api/playthroughs'))

  // Each needs its own id, which React uses to tell the rows apart.
  let nextId = 100
  const one = (name: string) => summary({ id: nextId++, game: named(name) })
  const headingOf = (name: string) => screen.getByRole('columnheader', { name: new RegExp(name) })

  it('asks the server to sort when a heading is clicked', async () => {
    const sent = serve({
      '': [one('Added Last'), one('Added First')],
      '?sort=rating&order=asc': [one('Low'), one('High')],
      '?sort=rating&order=desc': [one('High'), one('Low')],
    })
    const { user } = renderApp('/')
    await screen.findByRole('table')

    await user.click(within(headingOf('Rating')).getByRole('link'))
    await vi.waitFor(() => expect(listedGames()).toEqual(['Low', 'High']))
    expect(headingOf('Rating')).toHaveAttribute('aria-sort', 'ascending')

    await user.click(within(headingOf('Rating')).getByRole('link'))
    await vi.waitFor(() => expect(listedGames()).toEqual(['High', 'Low']))
    expect(headingOf('Rating')).toHaveAttribute('aria-sort', 'descending')
    expect(listRequests(sent)).toEqual([
      '/api/playthroughs',
      '/api/playthroughs?sort=rating&order=asc',
      '/api/playthroughs?sort=rating&order=desc',
    ])
  })

  it('reads the sorting from the address', async () => {
    const sent = serve({ '?sort=time_to_beat&order=desc': [one('Long'), one('Short')] })
    renderApp('/?sort=time_to_beat&order=desc')

    await screen.findByRole('table')

    expect(listedGames()).toEqual(['Long', 'Short'])
    expect(listRequests(sent)).toEqual(['/api/playthroughs?sort=time_to_beat&order=desc'])
  })

  it('ignores sorting and filters it does not know', async () => {
    const sent = serve({ '': [one('Only')] })
    renderApp('/?sort=price&order=up&status=lost&genre=x')

    await screen.findByRole('table')

    expect(listRequests(sent)).toEqual(['/api/playthroughs'])
  })

  it('filters by status, platform and genre', async () => {
    const sent = serve({
      '': [one('Anything')],
      '?status=completed': [one('Finished')],
      '?status=completed&platform=1': [one('Finished on PC')],
      '?status=completed&platform=1&genre=12': [one('Finished puzzle on PC')],
    })
    const { user } = renderApp('/')
    await screen.findByRole('table')
    await screen.findByRole('option', { name: puzzle.name })
    await screen.findByRole('option', { name: pc.name })

    await user.selectOptions(screen.getByLabelText('Status'), 'completed')
    await vi.waitFor(() => expect(listedGames()).toEqual(['Finished']))
    await user.selectOptions(screen.getByLabelText('Platform'), pc.name)
    await vi.waitFor(() => expect(listedGames()).toEqual(['Finished on PC']))
    await user.selectOptions(screen.getByLabelText('Genre'), puzzle.name)
    await vi.waitFor(() => expect(listedGames()).toEqual(['Finished puzzle on PC']))

    expect(listRequests(sent).at(-1)).toBe('/api/playthroughs?status=completed&platform=1&genre=12')
  })

  it('keeps filters and sorting when changing year, and the year when sorting', async () => {
    serve({
      '?sort=name&order=asc&status=completed': [
        summary({ id: 1, game: named('B') }),
        summary({ id: 2, game: named('A'), started_on: '2025-01-01', completed_on: '2025-02-01' }),
      ],
    })
    const { user } = renderApp('/?sort=name&order=asc&status=completed')
    await screen.findByRole('table')

    const tab = screen.getByRole('link', { name: '2025' })
    expect(tab).toHaveAttribute('href', '/?sort=name&order=asc&status=completed&year=2025')
    await user.click(tab)

    expect(listedGames()).toEqual(['A'])
    expect(within(headingOf('Rating')).getByRole('link')).toHaveAttribute(
      'href',
      '/?sort=rating&status=completed&year=2025',
    )
  })

  it('says when only other years match the filters', async () => {
    serve({
      '?status=completed': [summary({ started_on: '2020-01-01', completed_on: '2020-02-01' })],
    })
    renderApp('/?status=completed')

    expect(
      await screen.findByText('No playthroughs in 2026 match these filters. Choose another year above.'),
    ).toBeInTheDocument()
  })

  it('can clear the filters, even when they match nothing', async () => {
    const sent = serve({ '?status=dropped': [], '': [one('Anything')] })
    const { user } = renderApp('/?status=dropped')

    expect(await screen.findByText('No playthroughs match these filters.')).toBeInTheDocument()
    await user.click(screen.getByRole('link', { name: 'Clear filters' }))

    await vi.waitFor(() => expect(listedGames()).toEqual(['Anything']))
    expect(screen.queryByRole('link', { name: 'Clear filters' })).not.toBeInTheDocument()
    expect(listRequests(sent)).toEqual(['/api/playthroughs?status=dropped', '/api/playthroughs'])
  })
})
