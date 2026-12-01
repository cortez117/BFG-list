import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { bareGame, fullGame } from '../test/data'
import { apiError, jsonResponse, renderApp, stubFetch } from '../test/utils'

// Tests find things by their role and text, the way a person would, so they keep
// working when the styling or markup changes.
describe('GamesPage', () => {
  it('shows a loading message, then the games', async () => {
    const fetchMock = stubFetch().mockImplementation(async () => jsonResponse([fullGame, bareGame]))

    renderApp('/games')

    expect(screen.getByRole('status')).toHaveTextContent('Loading games')
    // findBy... waits for the element to appear; getBy... expects it already.
    expect(
      await screen.findByRole('row', {
        name: 'Example Game 2025 Adventure, Puzzle 40 h 30 min Edit Example Game',
      }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('row', { name: 'Mystery Game — — — Edit Mystery Game' }),
    ).toBeInTheDocument()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith('/api/games', expect.anything())
  })

  it('links to adding and editing games', async () => {
    stubFetch().mockImplementation(async () => jsonResponse([fullGame]))

    renderApp('/games')

    expect(screen.getByRole('link', { name: 'Add game' })).toHaveAttribute('href', '/games/new')
    expect(await screen.findByRole('link', { name: 'Edit Example Game' })).toHaveAttribute(
      'href',
      '/games/1/edit',
    )
  })

  it('says when there are no games', async () => {
    stubFetch().mockImplementation(async () => jsonResponse([]))

    renderApp('/games')

    expect(await screen.findByText('No games yet.')).toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('shows an error and can try again', async () => {
    stubFetch()
      .mockImplementationOnce(async () => jsonResponse(apiError('internal', 'something went wrong'), 500))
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
