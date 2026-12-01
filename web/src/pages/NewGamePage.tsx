import { useNavigate } from 'react-router'
import { useCreateGame } from '../api/games'
import { PageHeading } from '../components/PageHeading'
import { toFormValues } from '../games/formValues'
import { GameForm } from '../games/GameForm'

export function NewGamePage() {
  const navigate = useNavigate()
  const createGame = useCreateGame()

  return (
    <>
      <PageHeading>Add game</PageHeading>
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
