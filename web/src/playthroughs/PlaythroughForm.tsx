import { useQuery } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { gamesQuery } from '../api/games'
import { platformsQuery } from '../api/lookups'
import { statuses, type Game, type Platform, type PlaythroughInput, type Status } from '../api/types'
import { Field } from '../components/Field'
import { Empty, LoadError, Loading, SaveError } from '../components/StatusMessages'
import { buttonStyles, inputStyle, linkStyle } from '../components/styles'
import { toPlaythroughInput, type PlaythroughFormValues } from './formValues'
import { statusLabels } from './statusLabels'

interface PlaythroughFormProps {
  initialValues: PlaythroughFormValues
  submitLabel: string
  isSaving: boolean
  saveError: Error | null
  onSubmit: (input: PlaythroughInput) => void
  cancelTo: string
}

/** The form for both adding and editing a playthrough. */
export function PlaythroughForm(props: PlaythroughFormProps) {
  // The dropdowns need both lists, so wait for them before showing the form.
  const games = useQuery(gamesQuery)
  const platforms = useQuery(platformsQuery)

  if (games.isLoadingError || platforms.isLoadingError) {
    return (
      <LoadError
        title="Could not load the form"
        error={(games.error ?? platforms.error)!}
        onRetry={() => {
          games.refetch()
          platforms.refetch()
        }}
      />
    )
  }
  if (games.isPending || platforms.isPending) return <Loading label="Loading the form…" />
  if (games.data.length === 0) {
    return (
      <Empty>
        A playthrough needs a game.{' '}
        <Link to="/games/new" className={linkStyle}>
          Add your first game
        </Link>
        .
      </Empty>
    )
  }
  return <Fields {...props} games={games.data} platforms={platforms.data} />
}

type FieldsProps = PlaythroughFormProps & { games: Game[]; platforms: Platform[] }

function Fields(props: FieldsProps) {
  const { games, platforms, initialValues, submitLabel, isSaving, saveError, onSubmit } = props
  const [values, setValues] = useState(initialValues)

  function set<K extends keyof PlaythroughFormValues>(field: K, value: PlaythroughFormValues[K]) {
    setValues((current) => ({ ...current, [field]: value }))
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault()
    onSubmit(toPlaythroughInput(values))
  }

  return (
    <form onSubmit={handleSubmit} className="max-w-xl space-y-4">
      <div>
        <Field label="Game">
          <select
            required
            value={values.gameId}
            onChange={(event) => set('gameId', event.target.value)}
            className={inputStyle}
          >
            <option value="">Choose a game…</option>
            {games.map((game) => (
              <option key={game.id} value={game.id}>
                {/* The year tells apart games that share a name. */}
                {game.release_year ? `${game.name} (${game.release_year})` : game.name}
              </option>
            ))}
          </select>
        </Field>
        <p className="mt-1 text-sm">
          Not listed?{' '}
          <Link to="/games/new" className={linkStyle}>
            Add it to your games
          </Link>{' '}
          first.
        </p>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Platform">
          <select
            value={values.platformId}
            onChange={(event) => set('platformId', event.target.value)}
            className={inputStyle}
          >
            <option value="">Not set</option>
            {platforms.map((platform) => (
              <option key={platform.id} value={platform.id}>
                {platform.name}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Status">
          <select
            value={values.status}
            onChange={(event) => set('status', event.target.value as Status)}
            className={inputStyle}
          >
            {statuses.map((status) => (
              <option key={status} value={status}>
                {statusLabels[status]}
              </option>
            ))}
          </select>
        </Field>
        {/* A date input's value is always "2026-09-01" or empty. */}
        <Field label="Started on">
          <input
            type="date"
            min="1950-01-01"
            max="2100-12-31"
            value={values.startedOn}
            onChange={(event) => set('startedOn', event.target.value)}
            className={inputStyle}
          />
        </Field>
        <Field label="Completed on">
          <input
            type="date"
            min={values.startedOn || '1950-01-01'}
            max="2100-12-31"
            value={values.completedOn}
            onChange={(event) => set('completedOn', event.target.value)}
            className={inputStyle}
          />
        </Field>
        <Field label="Rating (0 to 10)">
          <input
            type="number"
            min={0}
            max={10}
            step={0.1}
            value={values.rating}
            onChange={(event) => set('rating', event.target.value)}
            className={inputStyle}
          />
        </Field>
      </div>

      <Field label="Final thoughts">
        <textarea
          rows={5}
          maxLength={10_000}
          value={values.finalThoughts}
          onChange={(event) => set('finalThoughts', event.target.value)}
          className={inputStyle}
        />
      </Field>

      {saveError && <SaveError title="Could not save the playthrough" error={saveError} />}

      <div className="flex gap-2">
        <button type="submit" disabled={isSaving} className={buttonStyles.primary}>
          {isSaving ? 'Saving…' : submitLabel}
        </button>
        <Link to={props.cancelTo} className={buttonStyles.secondary}>
          Cancel
        </Link>
      </div>
    </form>
  )
}
