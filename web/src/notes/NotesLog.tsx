import { useState } from 'react'
import { useCreateNote, useDeleteNote, useUpdateNote } from '../api/notes'
import type { Note } from '../api/types'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { Empty } from '../components/StatusMessages'
import { buttonStyles } from '../components/styles'
import { formatDateTime } from '../format'
import { NoteForm } from './NoteForm'
import { changedNoteFields, toFormValues, toNoteInput } from './noteValues'

interface NotesLogProps {
  playthroughId: number
  notes: Note[]
}

/** A playthrough's dated notes, oldest first like a diary, and a form to add one. */
export function NotesLog({ playthroughId, notes }: NotesLogProps) {
  return (
    <section aria-labelledby="notes-heading">
      <h2 id="notes-heading" className="mb-3 text-xl font-semibold text-zinc-950 dark:text-white">
        Notes
      </h2>
      {notes.length === 0 ? (
        <Empty>No notes yet. Write the first one below.</Empty>
      ) : (
        <ol className="divide-y divide-zinc-200 dark:divide-zinc-800">
          {notes.map((note) => (
            <NoteItem key={note.id} playthroughId={playthroughId} note={note} />
          ))}
        </ol>
      )}
      <AddNote playthroughId={playthroughId} />
    </section>
  )
}

function AddNote({ playthroughId }: { playthroughId: number }) {
  const createNote = useCreateNote(playthroughId)
  // Changing a component's key makes React start it again from scratch. That
  // empties the form after a note is saved.
  const [formKey, setFormKey] = useState(0)

  return (
    <div className="mt-6 max-w-xl">
      <h3 className="mb-2 font-semibold text-zinc-950 dark:text-white">Add a note</h3>
      <NoteForm
        key={formKey}
        initialValues={toFormValues()}
        requireDate={false}
        submitLabel="Add note"
        isSaving={createNote.isPending}
        saveError={createNote.error}
        onSubmit={(values) =>
          createNote.mutate(toNoteInput(values), { onSuccess: () => setFormKey((key) => key + 1) })
        }
      />
    </div>
  )
}

function NoteItem({ playthroughId, note }: { playthroughId: number; note: Note }) {
  const updateNote = useUpdateNote(playthroughId, note.id)
  const deleteNote = useDeleteNote(playthroughId, note.id)
  const [isEditing, setIsEditing] = useState(false)
  const [isConfirming, setIsConfirming] = useState(false)
  const when = formatDateTime(note.noted_at)

  if (isEditing) {
    const initialValues = toFormValues(note)
    return (
      <li className="max-w-xl py-4">
        <NoteForm
          initialValues={initialValues}
          requireDate
          submitLabel="Save note"
          isSaving={updateNote.isPending}
          saveError={updateNote.error}
          onSubmit={(values) => {
            const changes = changedNoteFields(initialValues, values)
            if (Object.keys(changes).length === 0) {
              setIsEditing(false)
              return
            }
            updateNote.mutate(changes, { onSuccess: () => setIsEditing(false) })
          }}
          onCancel={() => {
            setIsEditing(false)
            updateNote.reset() // forget an earlier error
          }}
        />
      </li>
    )
  }

  return (
    <li className="py-4">
      {/* <time> marks the text as a moment, which machines can read. */}
      <time dateTime={note.noted_at} className="text-sm text-zinc-500 dark:text-zinc-400">
        {when}
      </time>
      {/* pre-wrap keeps the line breaks that were typed. */}
      <p className="mt-1 whitespace-pre-wrap">{note.body}</p>
      <div className="mt-2 flex gap-2">
        <button
          type="button"
          onClick={() => setIsEditing(true)}
          aria-label={`Edit note from ${when}`}
          className={buttonStyles.secondary}
        >
          Edit
        </button>
        <button
          type="button"
          onClick={() => setIsConfirming(true)}
          aria-label={`Delete note from ${when}`}
          className={buttonStyles.secondary}
        >
          Delete
        </button>
      </div>

      {isConfirming && (
        <ConfirmDialog
          title="Delete this note?"
          confirmLabel="Delete"
          isBusy={deleteNote.isPending}
          error={deleteNote.error}
          onCancel={() => {
            setIsConfirming(false)
            deleteNote.reset()
          }}
          onConfirm={() => deleteNote.mutate()}
        >
          The note from {when} will be deleted. It cannot be undone.
        </ConfirmDialog>
      )}
    </li>
  )
}
