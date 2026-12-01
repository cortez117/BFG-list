import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { Game } from '../api/types'
import { jsonResponse, renderApp, stubFetch } from '../test/utils'

const fullGame: Game = {
  id: 1,
  igdb_id: null,
  name: 'Example Game',
  cover_url: null,
  release_year: 2025,
  genres: [
    { id: 1, name: 'Adventure' },
    { id: 12, name: 'Puzzle' },
  ],
  time_to_beat_minutes: 2430,
  time_to_beat_source: 'manual',
}

const bareGame: Game = {
  id: 2,
  igdb_id: null,
  name: 'Mystery Game',
  cover_url: null,
  release_year: null,
  genres: [],
  time_to_beat_minutes: null,
  time_to_beat_source: null,
}

// Tests find things by their role and text, the way a person would, so they keep
// working when the styling or markup changes.
describe('GamesPage', () => {
  it('shows a loading message, then the games', async () => {
    const fetchMock = stubFetch().mockImplementation(async () => jsonResponse([fullGame, bareGame]))

    renderApp('/games')

    expect(screen.getByRole('status')).toHaveTextContent('Loading games')
    // findBy... waits for the element to appear; getBy... expects it already.
    expect(
      await screen.findByRole('row', { name: 'Example Game 2025 Adventure, Puzzle 40 h 30 min' }),
    ).toBeInTheDocument()
    expect(screen.getByRole('row', { name: 'Mystery Game — — —' })).toBeInTheDocument()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith('/api/games', expect.anything())
  })

  it('says when there are no games', async () => {
    stubFetch().mockImplementation(async () => jsonResponse([]))

    renderApp('/games')

    expect(await screen.findByText('No games yet.')).toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('shows an error and can try again', async () => {
    const error = { error: { code: 'internal', message: 'something went wrong' } }
    stubFetch()
      .mockImplementationOnce(async () => jsonResponse(error, 500))
      .mockImplementation(async () => jsonResponse([fullGame]))

    const { user } = renderApp('/games')

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Could not load your games')
    expect(alert).toHaveTextContent('something went wrong')

    await user.click(screen.getByRole('button', { name: 'Try again' }))

    expect(await screen.findByText('Example Game')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})
