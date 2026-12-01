import { screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { bareGame, detail, fullGame, platforms } from '../test/data'
import { apiError, fakeApi, jsonResponse, renderApp, type SentRequest } from '../test/utils'

beforeEach(() => {
  vi.setSystemTime(new Date(2026, 11, 1))
})
afterEach(() => {
  vi.useRealTimers()
})

const note = (id: number) => ({ id, noted_at: '2026-09-02T20:00:00Z', body: `note ${id}` })

function editRoutes(extra: Record<string, () => Response> = {}) {
  return fakeApi({
    'GET /api/playthroughs/1': () => jsonResponse(detail()),
    'GET /api/playthroughs': () => jsonResponse([]),
    'GET /api/games': () => jsonResponse([fullGame, bareGame]),
    'GET /api/platforms': () => jsonResponse(platforms),
    ...extra,
  })
}

const changes = (sent: SentRequest[]) => sent.filter((request) => request.method !== 'GET')

async function openForm() {
  const rendered = renderApp('/playthroughs/1/edit')
  await screen.findByRole('combobox', { name: 'Game' })
  return rendered
}

describe('EditPlaythroughPage', () => {
  it("starts with the playthrough's values", async () => {
    editRoutes()

    await openForm()

    expect(screen.getByRole('combobox', { name: 'Game' })).toHaveValue('1')
    expect(screen.getByRole('combobox', { name: 'Platform' })).toHaveValue('1')
    expect(screen.getByRole('combobox', { name: 'Status' })).toHaveValue('completed')
    expect(screen.getByLabelText('Started on')).toHaveValue('2026-09-01')
    expect(screen.getByLabelText('Completed on')).toHaveValue('2026-10-15')
    expect(screen.getByRole('spinbutton', { name: 'Rating (0 to 10)' })).toHaveValue(9)
    expect(screen.getByRole('textbox', { name: 'Final thoughts' })).toHaveValue('Great.')
  })

  it('sends only what changed, including a different game', async () => {
    const sent = editRoutes({ 'PATCH /api/playthroughs/1': () => jsonResponse(detail()) })
    const { user } = await openForm()

    await user.selectOptions(screen.getByRole('combobox', { name: 'Game' }), 'Mystery Game')
    await user.selectOptions(screen.getByRole('combobox', { name: 'Platform' }), 'Not set')
    await user.clear(screen.getByRole('textbox', { name: 'Final thoughts' }))
    await user.click(screen.getByRole('button', { name: 'Save changes' }))

    expect(await screen.findByRole('heading', { name: 'Playthroughs' })).toBeInTheDocument()
    expect(changes(sent)).toEqual([
      {
        method: 'PATCH',
        path: '/api/playthroughs/1',
        body: { game_id: 2, platform_id: null, final_thoughts: null },
      },
    ])
  })

  it('sends nothing when nothing changed', async () => {
    const sent = editRoutes()
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Save changes' }))

    expect(await screen.findByRole('heading', { name: 'Playthroughs' })).toBeInTheDocument()
    expect(changes(sent)).toEqual([])
  })

  it.each([
    [[], 'This permanently deletes the playthrough. The game stays'],
    [[note(1)], 'This permanently deletes the playthrough and its note. The game stays'],
    [[note(1), note(2)], 'This permanently deletes the playthrough and its 2 notes. The game stays'],
  ])('warns what deleting removes', async (notes, warning) => {
    editRoutes({ 'GET /api/playthroughs/1': () => jsonResponse(detail({ notes })) })
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Delete playthrough' }))

    expect(screen.getByRole('dialog')).toHaveTextContent(warning)
  })

  it('deletes once confirmed', async () => {
    const sent = editRoutes({
      'DELETE /api/playthroughs/1': () => new Response(null, { status: 204 }),
    })
    const { user } = await openForm()

    await user.click(screen.getByRole('button', { name: 'Delete playthrough' }))
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }))

    expect(await screen.findByText('No playthroughs yet.')).toBeInTheDocument()
    expect(changes(sent)).toEqual([
      { method: 'DELETE', path: '/api/playthroughs/1', body: undefined },
    ])
  })

  it('says when the playthrough does not exist', async () => {
    fakeApi({
      'GET /api/playthroughs/9': () =>
        jsonResponse(apiError('not_found', 'playthrough 9 not found'), 404),
    })

    renderApp('/playthroughs/9/edit')

    expect(await screen.findByRole('alert')).toHaveTextContent('playthrough 9 not found')
  })
})
