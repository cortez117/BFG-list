import { useQuery } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { genresQuery } from '../api/lookups'
import type { GameInput } from '../api/types'
import { Field } from '../components/Field'
import { LoadError, Loading, SaveError } from '../components/StatusMessages'
import { buttonStyles, inputStyle } from '../components/styles'
import { toGameInput, type GameFormValues } from './formValues'

interface GameFormProps {
  initialValues: GameFormValues
  submitLabel: string
  isSaving: boolean
  saveError: Error | null
  onSubmit: (input: GameInput) => void
}

/** The form for both adding and editing a game. The page decides what saving does. */
export function GameForm({ initialValues, submitLabel, isSaving, saveError, onSubmit }: GameFormProps) {
  // "Controlled" inputs: React state holds what is typed, and the inputs show it.
  const [values, setValues] = useState(initialValues)

  function set<K extends keyof GameFormValues>(field: K, value: GameFormValues[K]) {
    // State is replaced, never edited, so React can tell that it changed.
    setValues((current) => ({ ...current, [field]: value }))
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault() // stop the browser reloading the page
    onSubmit(toGameInput(values))
  }

  // The browser checks required, min, max and type="url" before submitting. The
  // API checks everything again and has the final say.
  return (
    <form onSubmit={handleSubmit} className="max-w-xl space-y-4">
      <Field label="Name">
        <input
          type="text"
          required
          maxLength={200}
          value={values.name}
          onChange={(event) => set('name', event.target.value)}
          className={inputStyle}
        />
      </Field>
      <Field label="Release year">
        <input
          type="number"
          min={1950}
          max={2100}
          value={values.releaseYear}
          onChange={(event) => set('releaseYear', event.target.value)}
          className={inputStyle}
        />
      </Field>
      <Field label="Cover image URL">
        <input
          type="url"
          value={values.coverUrl}
          onChange={(event) => set('coverUrl', event.target.value)}
          className={inputStyle}
        />
      </Field>

      {/* A fieldset groups related inputs, and its legend names the group. */}
      <fieldset>
        <legend className="text-sm font-semibold">Time to beat</legend>
        <div className="grid max-w-xs grid-cols-2 gap-4">
          <Field label="Hours">
            <input
              type="number"
              min={0}
              value={values.hours}
              onChange={(event) => set('hours', event.target.value)}
              className={inputStyle}
            />
          </Field>
          <Field label="Minutes">
            <input
              type="number"
              min={0}
              max={59}
              value={values.minutes}
              onChange={(event) => set('minutes', event.target.value)}
              className={inputStyle}
            />
          </Field>
        </div>
      </fieldset>

      <GenrePicker selected={values.genreIds} onChange={(ids) => set('genreIds', ids)} />

      {saveError && <SaveError title="Could not save the game" error={saveError} />}

      <div className="flex gap-2">
        {/* Disabled while saving, so a double click cannot save twice. */}
        <button type="submit" disabled={isSaving} className={buttonStyles.primary}>
          {isSaving ? 'Saving…' : submitLabel}
        </button>
        <Link to="/games" className={buttonStyles.secondary}>
          Cancel
        </Link>
      </div>
    </form>
  )
}

interface GenrePickerProps {
  selected: number[]
  onChange: (ids: number[]) => void
}

// This component does not keep the selection itself. The form owns it and passes
// it down, with a function for changing it ("lifting state up").
function GenrePicker({ selected, onChange }: GenrePickerProps) {
  const genres = useQuery(genresQuery)

  function toggle(id: number, checked: boolean) {
    onChange(checked ? [...selected, id] : selected.filter((other) => other !== id))
  }

  return (
    <fieldset>
      <legend className="text-sm font-semibold">Genres</legend>
      {genres.isPending ? (
        <Loading label="Loading genres…" />
      ) : genres.isLoadingError ? (
        <LoadError title="Could not load genres" error={genres.error} onRetry={() => genres.refetch()} />
      ) : (
        <div className="mt-1 grid gap-x-4 gap-y-1 sm:grid-cols-2">
          {genres.data.map((genre) => (
            <label key={genre.id} className="flex items-center gap-2">
              <input
                type="checkbox"
                checked={selected.includes(genre.id)}
                onChange={(event) => toggle(genre.id, event.target.checked)}
                className="accent-violet-700"
              />
              {genre.name}
            </label>
          ))}
        </div>
      )}
    </fieldset>
  )
}
