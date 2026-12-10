import { useQuery } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { gamesQuery } from '../api/games'
import { useImportGame } from '../api/igdb'
import { platformsQuery } from '../api/lookups'
import {
  statuses,
  type Game,
  type IgdbResult,
  type Platform,
  type PlaythroughInput,
  type Status,
} from '../api/types'
import { Field } from '../components/Field'
import { LoadError, Loading, SaveError } from '../components/StatusMessages'
import { buttonStyles, inputStyle, linkStyle } from '../components/styles'
import { useFieldErrors } from '../components/useFieldErrors'
import { IgdbSearch } from '../games/IgdbSearch'
import { checkPlaythrough, toPlaythroughInput, type PlaythroughFormValues } from './formValues'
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
  return <Fields {...props} games={games.data} platforms={platforms.data} />
}

type FieldsProps = PlaythroughFormProps & { games: Game[]; platforms: Platform[] }

function Fields(props: FieldsProps) {
  const { games, platforms, initialValues, submitLabel, isSaving, saveError, onSubmit } = props
  const [values, setValues] = useState(initialValues)
  const { errors, check, clear } = useFieldErrors()

  function set<K extends keyof PlaythroughFormValues>(field: K, value: PlaythroughFormValues[K]) {
    setValues((current) => ({ ...current, [field]: value }))
    clear(field)
    // The completion date is checked against the start date.
    if (field === 'startedOn') clear('completedOn')
    // Hours and minutes make one value.
    if (field === 'playedHours' || field === 'playedMinutes') clear('playedHours', 'playedMinutes')
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (check(event.currentTarget, checkPlaythrough(values))) {
      onSubmit(toPlaythroughInput(values))
    }
  }

  return (
    <form onSubmit={handleSubmit} noValidate className="max-w-xl space-y-4">
      <div>
        <Field label="Game" error={errors.gameId}>
          <select
            name="gameId"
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
        <FindGame onFound={(id) => set('gameId', String(id))} />
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Platform" error={errors.platformId}>
          <select
            name="platformId"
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
        <Field label="Status" error={errors.status}>
          <select
            name="status"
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
        <Field label="Started on" error={errors.startedOn}>
          <input
            name="startedOn"
            type="date"
            min="1950-01-01"
            max="2100-12-31"
            value={values.startedOn}
            onChange={(event) => set('startedOn', event.target.value)}
            className={inputStyle}
          />
        </Field>
        <Field label="Completed on" error={errors.completedOn}>
          <input
            name="completedOn"
            type="date"
            min={values.startedOn || '1950-01-01'}
            max="2100-12-31"
            value={values.completedOn}
            onChange={(event) => set('completedOn', event.target.value)}
            className={inputStyle}
          />
        </Field>
        <Field label="Rating (0 to 10)" error={errors.rating}>
          <input
            name="rating"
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

      <fieldset>
        <legend className="text-sm font-semibold">Time played</legend>
        <div className="grid max-w-xs grid-cols-2 gap-4">
          <Field label="Hours" error={errors.playedHours}>
            <input
              name="playedHours"
              type="number"
              min={0}
              value={values.playedHours}
              onChange={(event) => set('playedHours', event.target.value)}
              className={inputStyle}
            />
          </Field>
          <Field label="Minutes" error={errors.playedMinutes}>
            <input
              name="playedMinutes"
              type="number"
              min={0}
              max={59}
              value={values.playedMinutes}
              onChange={(event) => set('playedMinutes', event.target.value)}
              className={inputStyle}
            />
          </Field>
        </div>
        <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
          Optional. If a completed playthrough has none, the game's time to beat is used.
        </p>
      </fieldset>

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

// For a game that is not in the dropdown. It stays on this page, so nothing typed
// into the playthrough form is lost.
function FindGame({ onFound }: { onFound: (gameId: number) => void }) {
  const [isOpen, setIsOpen] = useState(false)
  const importGame = useImportGame()

  function choose(gameId: number) {
    onFound(gameId)
    setIsOpen(false)
  }

  function pick(result: IgdbResult) {
    if (result.game_id !== null) choose(result.game_id)
    else importGame.mutate(result.igdb_id, { onSuccess: (game) => choose(game.id) })
  }

  const added = importGame.data
  return (
    <div className="mt-1 space-y-2">
      <button
        type="button"
        aria-expanded={isOpen}
        onClick={() => setIsOpen(!isOpen)}
        className={`${linkStyle} cursor-pointer text-sm`}
      >
        {isOpen ? 'Close the search' : 'Not listed? Search IGDB'}
      </button>
      {isOpen && (
        <div className="space-y-3 rounded-lg border border-zinc-200 p-3 dark:border-zinc-800">
          <IgdbSearch onPick={pick} pickLabel="Choose" isBusy={importGame.isPending} />
          {importGame.error && <SaveError title="Could not add the game" error={importGame.error} />}
          <p className="text-sm">
            Not on IGDB?{' '}
            <Link to="/games/new" className={linkStyle}>
              Add it by hand
            </Link>{' '}
            (this leaves the form).
          </p>
        </div>
      )}
      {added && added.time_to_beat_minutes === null && (
        <p role="status" className="text-sm">
          IGDB has no time to beat for {added.name}. You can add one later by editing the game.
        </p>
      )}
    </div>
  )
}
