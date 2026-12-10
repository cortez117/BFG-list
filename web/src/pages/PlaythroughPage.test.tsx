import { screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Note } from '../api/types'
import { detail } from '../test/data'
import { apiError, fakeApi, jsonResponse, renderApp, type SentRequest } from '../test/utils'

beforeEach(() => {
  vi.setSystemTime(new Date(2026, 11, 1))
  vi.stubEnv('TZ', 'Europe/Paris')
})
afterEach(() => {
  vi.useRealTimers()
})

const early: Note = { id: 10, noted_at: '2026-09-03T21:10:00Z', body: 'Combat clicked.' }
const late: Note = { id: 11, noted_at: '2026-09-20T22:45:00Z', body: 'Act 2 drags.' }

/**
 * A fake API that remembers its notes, as the real one does: after a change, the
 * next fetch of the playthrough shows it.
 */
function notesApi(initial: Note[]) {
  let notes = initial
  const sent = fakeApi({
    'GET /api/playthroughs/1': () => jsonResponse(detail({ notes })),
    'GET /api/playthroughs': () => jsonResponse([]),
    'POST /api/playthroughs/1/notes': (body) => {
      const created = { id: 99, noted_at: '2026-11-30T12:00:00Z', body: '', ...(body as object) }
      notes = [...notes, created]
      return jsonResponse(created, 201)
    },
    'PATCH /api/playthroughs/1/notes/10': (body) => {
      notes = notes
        .map((n) => (n.id === 10 ? { ...n, ...(body as object) } : n))
        // Like the real API, keep the oldest first.
        .sort((a, b) => a.noted_at.localeCompare(b.noted_at))
      return jsonResponse(notes.find((n) => n.id === 10))
    },
    'DELETE /api/playthroughs/1/notes/10': () => {
      notes = notes.filter((n) => n.id !== 10)
      return new Response(null, { status: 204 })
    },
  })
  return sent
}

const changes = (sent: SentRequest[]) => sent.filter((request) => request.method !== 'GET')

/** The text of each note, in the order shown. */
function shownNotes() {
  const log = screen.getByRole('region', { name: 'Notes' })
  return within(log)
    .queryAllByRole('listitem')
    .map((item) => item.querySelector('p')?.textContent)
}

async function openPage() {
  const rendered = renderApp('/playthroughs/1')
  await screen.findByRole('heading', { name: 'Example Game', level: 1 })
  return rendered
}

describe('PlaythroughPage details', () => {
  it('shows the playthrough and its game', async () => {
    notesApi([])

    await openPage()

    const facts = Object.fromEntries(
      screen.getAllByRole('term').map((term) => [term.textContent, term.nextElementSibling?.textContent]),
    )
    expect(facts).toMatchObject({
      Platform: 'PC',
      Status: 'Completed',
      Rating: '9.0',
      'Time to beat': '40 h 30 min',
      Released: '2025',
      Genres: 'Adventure, Puzzle',
    })
    expect(screen.getByText('Great.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Edit playthrough' })).toHaveAttribute(
      'href',
      '/playthroughs/1/edit',
    )
    // This one ran in the current year, so its tab is the plain home page.
    expect(screen.getByRole('link', { name: '← All playthroughs' })).toHaveAttribute('href', '/')
  })

  it('says when the playthrough does not exist', async () => {
    fakeApi({
      'GET /api/playthroughs/9': () =>
        jsonResponse(apiError('not_found', 'playthrough 9 not found'), 404),
    })

    renderApp('/playthroughs/9')

    expect(await screen.findByRole('alert')).toHaveTextContent('playthrough 9 not found')
  })

  it('treats an id that is not a number as an unknown page', () => {
    renderApp('/playthroughs/abc')

    expect(screen.getByRole('heading', { name: 'Page not found' })).toBeInTheDocument()
  })
})

describe('notes log', () => {
  it('shows the notes in date order, each with its time', async () => {
    notesApi([early, late])

    await openPage()

    expect(shownNotes()).toEqual(['Combat clicked.', 'Act 2 drags.'])
    const times = screen.getAllByText(/2026/, { selector: 'time' })
    expect(times.map((time) => time.getAttribute('datetime'))).toEqual([
      '2026-09-03T21:10:00Z',
      '2026-09-20T22:45:00Z',
    ])
  })

  it('says when there are no notes', async () => {
    notesApi([])

    await openPage()

    expect(screen.getByText('No notes yet. Write the first one below.')).toBeInTheDocument()
  })

  it('adds a note, and empties the form', async () => {
    const sent = notesApi([early])
    const { user } = await openPage()
    const box = screen.getByRole('textbox', { name: 'Note' })

    await user.type(box, 'Finally beat the boss.')
    await user.click(screen.getByRole('button', { name: 'Add note' }))

    expect(await screen.findByText('Finally beat the boss.')).toBeInTheDocument()
    expect(changes(sent)).toEqual([
      { method: 'POST', path: '/api/playthroughs/1/notes', body: { body: 'Finally beat the boss.' } },
    ])
    expect(screen.getByRole('textbox', { name: 'Note' })).toHaveValue('')
  })

  it('can date a new note in the past', async () => {
    const sent = notesApi([])
    const { user } = await openPage()

    await user.type(screen.getByRole('textbox', { name: 'Note' }), 'From last week.')
    await user.type(screen.getByLabelText(/Date and time/), '2026-09-03T23:10')
    await user.click(screen.getByRole('button', { name: 'Add note' }))

    await screen.findByText('From last week.')
    // 23:10 in Paris, which is two hours ahead of UTC.
    expect(changes(sent)[0].body).toEqual({ body: 'From last week.', noted_at: '2026-09-03T21:10:00.000Z' })
  })

  it('does not add an empty note', async () => {
    const sent = notesApi([])
    const { user } = await openPage()

    await user.click(screen.getByRole('button', { name: 'Add note' }))

    expect(changes(sent)).toEqual([])
  })

  it('keeps what was typed when adding fails', async () => {
    fakeApi({
      'GET /api/playthroughs/1': () => jsonResponse(detail()),
      'POST /api/playthroughs/1/notes': () => jsonResponse(apiError('internal', 'something went wrong'), 500),
    })
    const { user } = await openPage()

    await user.type(screen.getByRole('textbox', { name: 'Note' }), 'Do not lose me.')
    await user.click(screen.getByRole('button', { name: 'Add note' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('something went wrong')
    expect(screen.getByRole('textbox', { name: 'Note' })).toHaveValue('Do not lose me.')
  })
})

describe('editing and deleting notes', () => {
  /** Opens the first note for editing. `form` finds things inside that note. */
  async function startEditing() {
    const sent = notesApi([early, late])
    const rendered = await openPage()
    await rendered.user.click(screen.getAllByRole('button', { name: /Edit note from/ })[0])
    return { ...rendered, sent, form: within(screen.getAllByRole('listitem')[0]) }
  }

  it('starts with the note’s text and date', async () => {
    const { form } = await startEditing()

    expect(form.getByRole('textbox', { name: 'Note' })).toHaveValue('Combat clicked.')
    expect(form.getByLabelText('Date and time')).toHaveValue('2026-09-03T23:10')
  })

  it('sends only the text when only the text changed', async () => {
    const { user, sent, form } = await startEditing()

    await user.clear(form.getByRole('textbox', { name: 'Note' }))
    await user.type(form.getByRole('textbox', { name: 'Note' }), 'Combat really clicked.')
    await user.click(form.getByRole('button', { name: 'Save note' }))

    expect(await screen.findByText('Combat really clicked.')).toBeInTheDocument()
    expect(changes(sent)).toEqual([
      { method: 'PATCH', path: '/api/playthroughs/1/notes/10', body: { body: 'Combat really clicked.' } },
    ])
    expect(screen.queryByRole('button', { name: 'Save note' })).not.toBeInTheDocument()
  })

  it('sends only the date when only the date changed', async () => {
    const { user, sent, form } = await startEditing()

    await user.clear(form.getByLabelText('Date and time'))
    await user.type(form.getByLabelText('Date and time'), '2026-09-25T10:00')
    await user.click(form.getByRole('button', { name: 'Save note' }))

    await vi.waitFor(() => expect(changes(sent)).toHaveLength(1))
    expect(changes(sent)[0].body).toEqual({ noted_at: '2026-09-25T08:00:00.000Z' })
    // Dated after the other note now, so it moves below it.
    await vi.waitFor(() => expect(shownNotes()).toEqual(['Act 2 drags.', 'Combat clicked.']))
  })

  it('sends nothing when saved unchanged, or cancelled', async () => {
    const { user, sent, form } = await startEditing()

    await user.click(form.getByRole('button', { name: 'Save note' }))
    expect(screen.queryByRole('button', { name: 'Save note' })).not.toBeInTheDocument()

    await user.click(screen.getAllByRole('button', { name: /Edit note from/ })[0])
    const item = within(screen.getAllByRole('listitem')[0])
    await user.type(item.getByRole('textbox', { name: 'Note' }), ' more')
    await user.click(item.getByRole('button', { name: 'Cancel' }))

    expect(screen.queryByRole('button', { name: 'Save note' })).not.toBeInTheDocument()
    expect(screen.getByText('Combat clicked.')).toBeInTheDocument()
    expect(changes(sent)).toEqual([])
  })

  it('asks before deleting a note', async () => {
    const sent = notesApi([early, late])
    const { user } = await openPage()

    await user.click(screen.getAllByRole('button', { name: /Delete note from/ })[0])
    const dialog = screen.getByRole('dialog', { name: 'Delete this note?' })
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }))

    expect(changes(sent)).toEqual([])
    expect(shownNotes()).toEqual(['Combat clicked.', 'Act 2 drags.'])

    await user.click(screen.getAllByRole('button', { name: /Delete note from/ })[0])
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }))

    await vi.waitFor(() => expect(shownNotes()).toEqual(['Act 2 drags.']))
    expect(changes(sent)).toEqual([
      { method: 'DELETE', path: '/api/playthroughs/1/notes/10', body: undefined },
    ])
  })
})
