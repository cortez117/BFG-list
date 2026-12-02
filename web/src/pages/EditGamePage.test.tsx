import { screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { fullGame, genres } from '../test/data'
import { apiError, fakeApi, jsonResponse, renderApp, type SentRequest } from '../test/utils'

/** The routes the edit page needs; a test can add to or replace them. */
function editRoutes(extra: Record<string, () => Response> = {}) {
  return fakeApi({
    'GET /api/games/1': () => jsonResponse(fullGame),
    'GET /api/genres': () => jsonResponse(genres),
    'GET /api/games': () => jsonResponse([]),
    ...extra,
  })
}

/** The requests that change data. */
function changes(sent: SentRequest[]) {
  return sent.filter((request) => request.method !== 'GET')
}

/** Renders the edit page and waits until the form is ready. */
async function openForm() {
  const rendered = renderApp('/games/1/edit')
  await screen.findByRole('checkbox', { name: 'Puzzle' })
  return rendered
}

describe('EditGamePage', () => {
  it("starts with the game's values", async () => {
    editRoutes()

    await openForm()

    expect(screen.getByLabelText('Name')).toHaveValue('Example Game')
    expect(screen.getByLabelText('Release year')).toHaveValue(2025)
    expect(screen.getByLabelText('Cover image URL')).toHaveValue('https://example.com/cover.jpg')
    expect(screen.getByLabelText('Hours')).toHaveValue(40)
    expect(screen.getByLabelText('Minutes')).toHaveValue(30)
    expect(screen.getByRole('checkbox', { name: 'Adventure' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Fighting' })).not.toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Puzzle' })).toBeChecked()
  })

  it('sends only what changed', async () => {
    const sent = editRoutes({ 'PATCH /api/games/1': () => jsonResponse(fullGame) })
    const { user } = await openForm()

    await user.clear(screen.getByLabelText('Name'))
    await user.type(screen.getByLabelText('Name'), 'Renamed')
    await user.clear(screen.getByLabelText('Release year'))
    await user.click(screen.getByRole('button', { name: 'Save changes' }))

    expect(await screen.findByRole('heading', { name: 'Games' })).toBeInTheDocument()
    expect(changes(sent)).toEqual([
      { method: 'PATCH', path: '/api/games/1', body: { name: 'Renamed', release_year: null } },
    ])
  })

  it('sends nothing when nothing changed', async () => {
    const sent = editRoutes()
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Save changes' }))

    expect(await screen.findByRole('heading', { name: 'Games' })).toBeInTheDocument()
    expect(changes(sent)).toEqual([])
  })

  it('stays on the form when saving fails', async () => {
    editRoutes({
      'PATCH /api/games/1': () => jsonResponse(apiError('internal', 'something went wrong'), 500),
    })
    const { user } = await openForm()

    await user.type(screen.getByLabelText('Name'), ' II')
    await user.click(screen.getByRole('button', { name: 'Save changes' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('something went wrong')
    expect(screen.getByLabelText('Name')).toHaveValue('Example Game II')
  })

  it('asks before deleting, and can be cancelled', async () => {
    const sent = editRoutes()
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Delete game' }))

    const dialog = screen.getByRole('dialog', { name: 'Delete Example Game?' })
    expect(dialog).toHaveTextContent('playthroughs of it and their notes')

    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }))

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(changes(sent)).toEqual([])
  })

  it('deletes once confirmed, and returns to the list', async () => {
    const sent = editRoutes({ 'DELETE /api/games/1': () => new Response(null, { status: 204 }) })
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Delete game' }))
    await user.click(screen.getByRole('button', { name: 'Delete' }))

    expect(await screen.findByText('No games yet.')).toBeInTheDocument()
    expect(changes(sent)).toEqual([{ method: 'DELETE', path: '/api/games/1', body: undefined }])
    // The deleted game must not be asked for again.
    expect(sent.filter((request) => request.path === '/api/games/1' && request.method === 'GET')).toHaveLength(1)
  })

  it('keeps the dialog open when deleting fails, and forgets the error once closed', async () => {
    editRoutes({
      'DELETE /api/games/1': () => jsonResponse(apiError('internal', 'something went wrong'), 500),
    })
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Delete game' }))
    await user.click(screen.getByRole('button', { name: 'Delete' }))

    const dialog = screen.getByRole('dialog')
    expect(await within(dialog).findByRole('alert')).toHaveTextContent('something went wrong')

    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    await user.click(screen.getByRole('button', { name: 'Delete game' }))

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('says when the game does not exist', async () => {
    fakeApi({
      'GET /api/games/9': () => jsonResponse(apiError('not_found', 'game 9 not found'), 404),
    })

    renderApp('/games/9/edit')

    expect(await screen.findByRole('alert')).toHaveTextContent('game 9 not found')
    expect(screen.queryByRole('button', { name: 'Delete game' })).not.toBeInTheDocument()
  })

  it('treats an id that is not a number as an unknown page', () => {
    const sent = fakeApi({})

    renderApp('/games/abc/edit')

    expect(screen.getByRole('heading', { name: 'Page not found' })).toBeInTheDocument()
    expect(sent).toEqual([])
  })
})
