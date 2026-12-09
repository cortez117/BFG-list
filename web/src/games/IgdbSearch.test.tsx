// The search as used on the "Add game" page.
import { screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { fullGame, genres, result } from '../test/data'
import { apiError, fakeApi, jsonResponse, renderApp } from '../test/utils'

function routes(extra: Record<string, () => Response>) {
  return fakeApi({
    'GET /api/genres': () => jsonResponse(genres),
    'GET /api/games': () => jsonResponse([]),
    ...extra,
  })
}

async function searchFor(text: string) {
  const rendered = renderApp('/games/new')
  await rendered.user.type(screen.getByRole('searchbox', { name: 'Search IGDB' }), `${text}{Enter}`)
  return rendered
}

describe('adding a game from IGDB', () => {
  it('does not search until asked', async () => {
    const sent = routes({})
    const { user } = renderApp('/games/new')

    await user.type(screen.getByRole('searchbox'), 'hollow')

    expect(sent.filter((request) => request.path.includes('search'))).toEqual([])
  })

  it('lists matches and adds the chosen one', async () => {
    const sent = routes({
      'GET /api/games/search?q=hollow+knight': () =>
        jsonResponse([result(), result({ igdb_id: 101, name: 'Owned', game_id: 3 })]),
      'POST /api/games': () => jsonResponse(fullGame, 201),
    })
    const { user } = await searchFor('hollow knight')

    expect(await screen.findByText('2017 · In your games')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Add Found Game' }))

    expect(await screen.findByRole('heading', { name: 'Games' })).toBeInTheDocument()
    expect(sent).toContainEqual({ method: 'POST', path: '/api/games', body: { igdb_id: 100 } })
  })

  it('asks for the time to beat when IGDB has none', async () => {
    const imported = { ...fullGame, id: 9, time_to_beat_minutes: null, time_to_beat_source: null }
    routes({
      'GET /api/games/search?q=x': () => jsonResponse([result()]),
      'POST /api/games': () => jsonResponse(imported, 201),
      'GET /api/games/9': () => jsonResponse(imported),
    })
    const { user } = await searchFor('x')

    await user.click(await screen.findByRole('button', { name: 'Add Found Game' }))

    expect(await screen.findByText(/IGDB has no time to beat/)).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Edit game' })).toBeInTheDocument()
  })

  it('says when nothing matches', async () => {
    routes({ 'GET /api/games/search?q=zzz': () => jsonResponse([]) })

    await searchFor('zzz')

    expect(await screen.findByText('Nothing on IGDB matches “zzz”.')).toBeInTheDocument()
  })

  it('keeps the manual form usable when IGDB is down, and can try again', async () => {
    let down = true
    routes({
      'GET /api/games/search?q=x': () =>
        down
          ? jsonResponse(apiError('upstream_error', 'IGDB is not available right now'), 502)
          : jsonResponse([result()]),
    })
    const { user } = await searchFor('x')

    expect(await screen.findByRole('alert')).toHaveTextContent('IGDB is not available')
    expect(screen.getByRole('textbox', { name: 'Name' })).toBeEnabled()

    down = false
    await user.click(screen.getByRole('button', { name: 'Try again' }))
    await vi.waitFor(() => expect(screen.getByText('Found Game')).toBeInTheDocument())
  })
})
