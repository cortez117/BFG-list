import { useNavigate } from 'react-router'
import { useCreatePlaythrough } from '../api/playthroughs'
import { PageHeading } from '../components/PageHeading'
import { toFormValues } from '../playthroughs/formValues'
import { PlaythroughForm } from '../playthroughs/PlaythroughForm'
import { useCurrentYear } from '../playthroughs/useCurrentYear'
import { latestTab, tabPath } from '../playthroughs/years'

export function NewPlaythroughPage() {
  const navigate = useNavigate()
  const createPlaythrough = useCreatePlaythrough()
  const currentYear = useCurrentYear()

  return (
    <>
      <PageHeading>Add playthrough</PageHeading>
      <PlaythroughForm
        initialValues={toFormValues()}
        submitLabel="Add playthrough"
        isSaving={createPlaythrough.isPending}
        saveError={createPlaythrough.error}
        cancelTo="/"
        onSubmit={(input) =>
          createPlaythrough.mutate(input, {
            // Go to a year where the new entry can be seen.
            onSuccess: (saved) => navigate(tabPath(latestTab(saved, currentYear), currentYear)),
          })
        }
      />
    </>
  )
}
