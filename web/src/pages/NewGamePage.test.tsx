import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { fullGame, genres } from '../test/data'
import { apiError, fakeApi, jsonResponse, renderApp } from '../test/utils'

describe('NewGamePage', () => {
  it('saves the game and returns to the list', async () => {
    const sent = fakeApi({
      'GET /api/genres': () => jsonResponse(genres),
      'POST /api/games': () => jsonResponse(fullGame, 201),
      'GET /api/games': () => jsonResponse([fullGame]),
    })
    const { user } = renderApp('/games/new')

    await user.type(screen.getByLabelText('Name'), 'Example Game')
    await user.type(screen.getByLabelText('Release year'), '2025')
    await user.type(screen.getByLabelText('Hours'), '40')
    await user.type(screen.getByLabelText('Minutes'), '30')
    await user.click(await screen.findByRole('checkbox', { name: 'Puzzle' }))
    await user.click(screen.getByRole('button', { name: 'Add game' }))

    expect(await screen.findByRole('heading', { name: 'Games' })).toBeInTheDocument()
    expect(sent).toContainEqual({
      method: 'POST',
      path: '/api/games',
      body: {
        name: 'Example Game',
        release_year: 2025,
        cover_url: null,
        time_to_beat_minutes: 2430,
        genre_ids: [12],
      },
    })
  })

  it("keeps what was typed and shows the API's reason when saving fails", async () => {
    fakeApi({
      'GET /api/genres': () => jsonResponse(genres),
      'POST /api/games': () => jsonResponse(apiError('internal', 'something went wrong'), 500),
    })
    const { user } = renderApp('/games/new')

    await user.type(screen.getByLabelText('Name'), 'Example')
    await user.click(screen.getByRole('button', { name: 'Add game' }))

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Could not save the game')
    expect(alert).toHaveTextContent('something went wrong')
    expect(screen.getByLabelText('Name')).toHaveValue('Example')
    expect(screen.getByRole('button', { name: 'Add game' })).toBeEnabled()
  })

  it('says what is wrong and does not send the game', async () => {
    const sent = fakeApi({ 'GET /api/genres': () => jsonResponse(genres) })
    const { user } = renderApp('/games/new')
    const name = screen.getByLabelText('Name')

    await user.type(name, '   ')
    await user.type(screen.getByLabelText('Hours'), '0')
    await user.click(screen.getByRole('button', { name: 'Add game' }))

    expect(name).toHaveAccessibleDescription('Enter a name.')
    expect(name).toBeInvalid()
    expect(name).toHaveFocus() // the first bad input
    expect(screen.getByLabelText('Hours')).toHaveAccessibleDescription(
      'Enter more than zero, or leave both empty.',
    )
    expect(sent.filter((request) => request.method === 'POST')).toEqual([])

    // Typing removes that field's message, and only that one.
    await user.type(name, 'A')
    expect(name).toBeValid()
    expect(screen.getByLabelText('Hours')).toBeInvalid()
  })

  it('can be cancelled', async () => {
    const sent = fakeApi({
      'GET /api/genres': () => jsonResponse(genres),
      'GET /api/games': () => jsonResponse([]),
    })
    const { user } = renderApp('/games/new')

    await user.type(screen.getByLabelText('Name'), 'Never saved')
    await user.click(screen.getByRole('link', { name: 'Cancel' }))

    expect(await screen.findByText('No games yet.')).toBeInTheDocument()
    expect(sent.filter((request) => request.method !== 'GET')).toEqual([])
  })
})
