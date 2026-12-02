import { screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { bareGame, detail, fullGame, platforms, summary } from '../test/data'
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

  it('asks for a game first when there are none', async () => {
    formRoutes({ 'GET /api/games': () => jsonResponse([]) })

    renderApp('/playthroughs/new')

    expect(await screen.findByRole('link', { name: 'Add your first game' })).toHaveAttribute(
      'href',
      '/games/new',
    )
    expect(screen.queryByRole('button', { name: 'Add playthrough' })).not.toBeInTheDocument()
  })

  it('shows an error if the lists cannot be loaded', async () => {
    formRoutes({
      'GET /api/platforms': () => jsonResponse(apiError('internal', 'something went wrong'), 500),
    })

    renderApp('/playthroughs/new')

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the form')
  })
})
