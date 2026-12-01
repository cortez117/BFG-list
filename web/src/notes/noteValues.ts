// Converting between a note as the API has it and as its form holds it.
import type { Note, NoteInput } from '../api/types'

/** What a note form holds. */
export interface NoteFormValues {
  body: string
  /**
   * A date and time as a "datetime-local" input writes it, such as
   * "2026-09-03T23:10". It has no time zone: it means the reader's own.
   */
  notedAt: string
}

const pad = (n: number) => String(n).padStart(2, '0')

/** "2026-09-03T21:10:00Z" becomes the reader's local "2026-09-03T23:10". */
export function toLocalInputValue(moment: string): string {
  const date = new Date(moment)
  const day = `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
  return `${day}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

/** The reverse: the local "2026-09-03T23:10" becomes "2026-09-03T21:10:00.000Z". */
export function fromLocalInputValue(value: string): string {
  // Without a time zone on the end, the browser reads this as local time.
  return new Date(value).toISOString()
}

/** The values a form starts with: a note's, or blanks for a new one. */
export function toFormValues(note?: Note): NoteFormValues {
  return {
    body: note?.body ?? '',
    notedAt: note ? toLocalInputValue(note.noted_at) : '',
  }
}

/** What to send for a new note. Left blank, the date is "now", set by the API. */
export function toNoteInput(values: NoteFormValues): NoteInput {
  const body = values.body.trim()
  return values.notedAt === '' ? { body } : { body, noted_at: fromLocalInputValue(values.notedAt) }
}

/**
 * What to send for an edited note: only what the person changed. The form's date
 * is rounded to the minute, so sending it back untouched would lose the seconds.
 */
export function changedNoteFields(initial: NoteFormValues, current: NoteFormValues): Partial<NoteInput> {
  const changes: Partial<NoteInput> = {}
  if (current.body.trim() !== initial.body.trim()) changes.body = current.body.trim()
  if (current.notedAt !== initial.notedAt) changes.noted_at = fromLocalInputValue(current.notedAt)
  return changes
}
