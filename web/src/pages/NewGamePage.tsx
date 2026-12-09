import { useNavigate } from 'react-router'
import { useCreateGame } from '../api/games'
import { useImportGame } from '../api/igdb'
import type { IgdbResult } from '../api/types'
import { PageHeading } from '../components/PageHeading'
import { SaveError } from '../components/StatusMessages'
import { toFormValues } from '../games/formValues'
import { GameForm } from '../games/GameForm'
import { IgdbSearch } from '../games/IgdbSearch'

export function NewGamePage() {
  const navigate = useNavigate()
  const createGame = useCreateGame()
  const importGame = useImportGame()

  function pick(result: IgdbResult) {
    if (result.game_id !== null) {
      navigate(`/games/${result.game_id}/edit`)
      return
    }
    importGame.mutate(result.igdb_id, {
      onSuccess: (game) => {
        // IGDB does not know every game's time to beat, so ask for it.
        if (game.time_to_beat_minutes === null) {
          navigate(`/games/${game.id}/edit`, { state: { missingTimeToBeat: true } })
        } else {
          navigate('/games')
        }
      },
    })
  }

  return (
    <>
      <PageHeading>Add game</PageHeading>
      <div className="mb-8 max-w-xl space-y-3">
        <IgdbSearch onPick={pick} pickLabel="Add" isBusy={importGame.isPending} />
        {importGame.error && <SaveError title="Could not add the game" error={importGame.error} />}
      </div>

      <h2 className="mb-3 text-xl font-semibold text-zinc-950 dark:text-white">Or add it by hand</h2>
      <GameForm
        initialValues={toFormValues()}
        submitLabel="Add game"
        isSaving={createGame.isPending}
        saveError={createGame.error}
        // Go back to the list only if saving worked.
        onSubmit={(input) => createGame.mutate(input, { onSuccess: () => navigate('/games') })}
      />
    </>
  )
}
