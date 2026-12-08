import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router'
import { gameQuery, useDeleteGame, useUpdateGame } from '../api/games'
import type { Game, GameInput } from '../api/types'
import { changedFields } from '../changedFields'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { PageHeading } from '../components/PageHeading'
import { LoadError, Loading } from '../components/StatusMessages'
import { buttonStyles } from '../components/styles'
import { toFormValues, toGameInput } from '../games/formValues'
import { GameForm } from '../games/GameForm'
import { parseId } from '../parseId'
import { NotFoundPage } from './NotFoundPage'

export function EditGamePage() {
  // The ":gameId" part of the address, always as text.
  const id = parseId(useParams().gameId)
  if (id === null) return <NotFoundPage />

  // A new key for each game gives each its own fresh state.
  return <LoadGame key={id} id={id} />
}

// Waits for the game, so that the form can start with its values.
function LoadGame({ id }: { id: number }) {
  const game = useQuery(gameQuery(id))

  return (
    <>
      <PageHeading>Edit game</PageHeading>
      {game.isPending ? (
        <Loading label="Loading game…" />
      ) : game.isLoadingError ? (
        <LoadError title="Could not load the game" error={game.error} onRetry={() => game.refetch()} />
      ) : (
        <EditGame game={game.data} />
      )}
    </>
  )
}

function EditGame({ game }: { game: Game }) {
  const navigate = useNavigate()
  const updateGame = useUpdateGame(game.id)
  const deleteGame = useDeleteGame(game.id)
  const [isConfirming, setIsConfirming] = useState(false)
  // The values the form opened with. useState keeps this first copy even if the
  // game is fetched again, so changes are measured against what was on screen.
  const [initialValues] = useState(() => toFormValues(game))
  // Set by the page that imported the game, when IGDB had no time to beat.
  const { state } = useLocation()

  function save(input: GameInput) {
    const changes = changedFields(toGameInput(initialValues), input)
    if (Object.keys(changes).length === 0) {
      navigate('/games')
      return
    }
    updateGame.mutate(changes, { onSuccess: () => navigate('/games') })
  }

  function cancelDelete() {
    setIsConfirming(false)
    deleteGame.reset() // forget an earlier error
  }

  return (
    <>
      {state?.missingTimeToBeat && game.time_to_beat_minutes === null && (
        <p role="status" className="mb-4 max-w-xl rounded-lg border border-violet-300 p-3 dark:border-violet-800">
          {game.name} was added, but IGDB has no time to beat for it. Enter one below if you know it.
        </p>
      )}
      <GameForm
        initialValues={initialValues}
        submitLabel="Save changes"
        isSaving={updateGame.isPending}
        saveError={updateGame.error}
        onSubmit={save}
      />

      <div className="mt-10 max-w-xl border-t border-zinc-200 pt-4 dark:border-zinc-800">
        <button type="button" onClick={() => setIsConfirming(true)} className={buttonStyles.danger}>
          Delete game
        </button>
      </div>

      {isConfirming && (
        <ConfirmDialog
          title={`Delete ${game.name}?`}
          confirmLabel="Delete"
          isBusy={deleteGame.isPending}
          error={deleteGame.error}
          onCancel={cancelDelete}
          onConfirm={() =>
            // replace: Back should not return to the page of a deleted game.
            deleteGame.mutate(undefined, { onSuccess: () => navigate('/games', { replace: true }) })
          }
        >
          This permanently deletes the game, along with any playthroughs of it and their notes. It
          cannot be undone.
        </ConfirmDialog>
      )}
    </>
  )
}
