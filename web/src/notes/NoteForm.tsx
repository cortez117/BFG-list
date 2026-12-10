import { useState, type FormEvent } from 'react'
import { Field } from '../components/Field'
import { SaveError } from '../components/StatusMessages'
import { buttonStyles, inputStyle } from '../components/styles'
import { useFieldErrors } from '../components/useFieldErrors'
import { checkNote, type NoteFormValues } from './noteValues'

interface NoteFormProps {
  initialValues: NoteFormValues
  /** An existing note must keep a date. A new one can leave it blank for "now". */
  requireDate: boolean
  submitLabel: string
  isSaving: boolean
  saveError: Error | null
  onSubmit: (values: NoteFormValues) => void
  /** If given, the form shows a Cancel button. */
  onCancel?: () => void
}

/** The form for both adding a note and editing one. */
export function NoteForm(props: NoteFormProps) {
  const { initialValues, requireDate, submitLabel, isSaving, saveError, onSubmit, onCancel } = props
  const [values, setValues] = useState(initialValues)
  const { errors, check, clear } = useFieldErrors()

  function set(field: keyof NoteFormValues, value: string) {
    setValues((current) => ({ ...current, [field]: value }))
    clear(field)
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (check(event.currentTarget, checkNote(values, requireDate))) onSubmit(values)
  }

  return (
    <form onSubmit={handleSubmit} noValidate className="space-y-3">
      <Field label="Note" error={errors.body}>
        <textarea
          name="body"
          required
          rows={3}
          maxLength={10_000}
          value={values.body}
          onChange={(event) => set('body', event.target.value)}
          className={inputStyle}
        />
      </Field>
      <Field
        label={requireDate ? 'Date and time' : 'Date and time (blank for now)'}
        error={errors.notedAt}
      >
        <input
          name="notedAt"
          type="datetime-local"
          required={requireDate}
          min="1950-01-01T00:00"
          max="2100-12-31T23:59"
          value={values.notedAt}
          onChange={(event) => set('notedAt', event.target.value)}
          className={`${inputStyle} sm:max-w-xs`}
        />
      </Field>

      {saveError && <SaveError title="Could not save the note" error={saveError} />}

      <div className="flex gap-2">
        <button type="submit" disabled={isSaving} className={buttonStyles.primary}>
          {isSaving ? 'Saving…' : submitLabel}
        </button>
        {onCancel && (
          <button type="button" onClick={onCancel} disabled={isSaving} className={buttonStyles.secondary}>
            Cancel
          </button>
        )}
      </div>
    </form>
  )
}
