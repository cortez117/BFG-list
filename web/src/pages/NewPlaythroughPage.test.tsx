import { screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { bareGame, detail, fullGame, platforms, result, summary } from '../test/data'
import { apiError, fakeApi, jsonResponse, renderApp } from '../test/utils'

beforeEach(() => {
  vi.setSystemTime(new Date(2026, 11, 1))
})
afterEach(() => {
  vi.useRealTimers()
})

/** The routes the form needs; a test can add to or replace them. */
function formRoutes(extra: Record<string, () => Response> = {}) {
  return fakeApi({
    'GET /api/games': () => jsonResponse([fullGame, bareGame]),
    'GET /api/platforms': () => jsonResponse(platforms),
    ...extra,
  })
}

async function openForm() {
  const rendered = renderApp('/playthroughs/new')
  await screen.findByRole('combobox', { name: 'Game' })
  return rendered
}

const dropdown = (name: string) => screen.getByRole('combobox', { name })

describe('NewPlaythroughPage', () => {
  it('saves a playthrough and shows the year it belongs to', async () => {
    const saved = detail({ started_on: '2024-03-01', completed_on: '2024-04-02', rating: 8.7 })
    const sent = formRoutes({
      'POST /api/playthroughs': () => jsonResponse(saved, 201),
      'GET /api/playthroughs': () =>
        jsonResponse([summary({ started_on: '2024-03-01', completed_on: '2024-04-02' })]),
    })
    const { user } = await openForm()

    await user.selectOptions(dropdown('Game'), 'Example Game (2025)')
    await user.selectOptions(dropdown('Platform'), 'PC')
    await user.selectOptions(dropdown('Status'), 'Completed')
    await user.type(screen.getByLabelText('Started on'), '2024-03-01')
    await user.type(screen.getByLabelText('Completed on'), '2024-04-02')
    await user.type(screen.getByRole('spinbutton', { name: 'Rating (0 to 10)' }), '8.7')
    await user.type(screen.getByRole('textbox', { name: 'Final thoughts' }), 'Loved it.')
    await user.click(screen.getByRole('button', { name: 'Add playthrough' }))

    const nav = await screen.findByRole('navigation', { name: 'Years' })
    expect(nav.querySelector('[aria-current="page"]')).toHaveTextContent('2024')
    expect(sent).toContainEqual({
      method: 'POST',
      path: '/api/playthroughs',
      body: {
        game_id: 1,
        platform_id: 1,
        status: 'completed',
        started_on: '2024-03-01',
        completed_on: '2024-04-02',
        rating: 8.7,
        final_thoughts: 'Loved it.',
        minutes_played: null,
      },
    })
  })

  it('needs only a game', async () => {
    const sent = formRoutes({
      'POST /api/playthroughs': () => jsonResponse(detail(), 201),
      'GET /api/playthroughs': () => jsonResponse([]),
    })
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Add playthrough' }))
    expect(sent.filter((request) => request.method === 'POST')).toEqual([])

    await user.selectOptions(dropdown('Game'), 'Mystery Game')
    await user.click(screen.getByRole('button', { name: 'Add playthrough' }))

    expect(await screen.findByText('No playthroughs yet.')).toBeInTheDocument()
    expect(sent.find((request) => request.method === 'POST')?.body).toMatchObject({
      game_id: 2,
      platform_id: null,
      status: 'backlog',
      rating: null,
    })
  })

  it("keeps the form and shows the API's reason when saving fails", async () => {
    formRoutes({
      'POST /api/playthroughs': () =>
        jsonResponse(apiError('bad_request', 'completed_on cannot be before started_on'), 400),
    })
    const { user } = await openForm()

    await user.selectOptions(dropdown('Game'), 'Mystery Game')
    await user.click(screen.getByRole('button', { name: 'Add playthrough' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('cannot be before')
    expect(dropdown('Game')).toHaveValue('2')
  })

  it('finds a game on IGDB without losing what was typed', async () => {
    const imported = { ...bareGame, id: 5, igdb_id: 100, name: 'Imported' }
    // Like the real server, the list includes the game once it has been added.
    let games: (typeof imported)[] = []
    const sent = formRoutes({
      'GET /api/games': () => jsonResponse(games),
      'GET /api/games/search?q=imp': () => jsonResponse([result({ name: 'Imported' })]),
      'POST /api/games': () => {
        games = [imported]
        return jsonResponse(imported, 201)
      },
    })
    const { user } = await openForm()
    await user.type(screen.getByRole('textbox', { name: 'Final thoughts' }), 'Typed first.')

    await user.click(screen.getByRole('button', { name: 'Not listed? Search IGDB' }))
    await user.type(screen.getByRole('searchbox', { name: 'Search IGDB' }), 'imp{Enter}')
    // Enter searches; it must not submit the playthrough.
    await user.click(await screen.findByRole('button', { name: 'Choose Imported' }))

    await vi.waitFor(() => expect(dropdown('Game')).toHaveValue('5'))
    expect(screen.getByRole('textbox', { name: 'Final thoughts' })).toHaveValue('Typed first.')
    expect(screen.queryByRole('searchbox')).not.toBeInTheDocument()
    expect(screen.getByText(/no time to beat for Imported/)).toBeInTheDocument()
    expect(sent.filter((request) => request.method === 'POST')).toEqual([
      { method: 'POST', path: '/api/games', body: { igdb_id: 100 } },
    ])
  })

  it('chooses a game we already have without adding it again', async () => {
    const sent = formRoutes({
      'GET /api/games/search?q=myst': () => jsonResponse([result({ name: 'Mystery', game_id: 2 })]),
    })
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Not listed? Search IGDB' }))
    await user.type(screen.getByRole('searchbox'), 'myst')
    await user.click(screen.getByRole('button', { name: 'Search' }))
    await user.click(await screen.findByRole('button', { name: 'Choose Mystery' }))

    expect(dropdown('Game')).toHaveValue('2')
    expect(sent.every((request) => request.method === 'GET')).toBe(true)
  })

  it('shows an error if the lists cannot be loaded', async () => {
    formRoutes({
      'GET /api/platforms': () => jsonResponse(apiError('internal', 'something went wrong'), 500),
    })

    renderApp('/playthroughs/new')

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the form')
  })
})
