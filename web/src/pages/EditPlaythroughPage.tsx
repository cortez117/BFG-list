import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useNavigate, useParams } from 'react-router'
import { playthroughQuery, useDeletePlaythrough, useUpdatePlaythrough } from '../api/playthroughs'
import type { Playthrough, PlaythroughDetail, PlaythroughInput } from '../api/types'
import { changedFields } from '../changedFields'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { PageHeading } from '../components/PageHeading'
import { LoadError, Loading } from '../components/StatusMessages'
import { buttonStyles } from '../components/styles'
import { parseId } from '../parseId'
import { toFormValues, toPlaythroughInput } from '../playthroughs/formValues'
import { PlaythroughForm } from '../playthroughs/PlaythroughForm'
import { useCurrentYear } from '../playthroughs/useCurrentYear'
import { latestTab, tabPath } from '../playthroughs/years'
import { NotFoundPage } from './NotFoundPage'

export function EditPlaythroughPage() {
  const id = parseId(useParams().playthroughId)
  if (id === null) return <NotFoundPage />

  return <LoadPlaythrough key={id} id={id} />
}

function LoadPlaythrough({ id }: { id: number }) {
  const playthrough = useQuery(playthroughQuery(id))

  return (
    <>
      <PageHeading>Edit playthrough</PageHeading>
      {playthrough.isPending ? (
        <Loading label="Loading playthrough…" />
      ) : playthrough.isLoadingError ? (
        <LoadError
          title="Could not load the playthrough"
          error={playthrough.error}
          onRetry={() => playthrough.refetch()}
        />
      ) : (
        <EditPlaythrough playthrough={playthrough.data} />
      )}
    </>
  )
}

function EditPlaythrough({ playthrough }: { playthrough: PlaythroughDetail }) {
  const navigate = useNavigate()
  const currentYear = useCurrentYear()
  /** The year tab a playthrough can be found under. */
  const homeOf = (p: Playthrough) => tabPath(latestTab(p, currentYear), currentYear)
  const updatePlaythrough = useUpdatePlaythrough(playthrough.id)
  const deletePlaythrough = useDeletePlaythrough(playthrough.id)
  const [isConfirming, setIsConfirming] = useState(false)
  const [initialValues] = useState(() => toFormValues(playthrough))

  function save(input: PlaythroughInput) {
    const changes = changedFields(toPlaythroughInput(initialValues), input)
    if (Object.keys(changes).length === 0) {
      navigate(homeOf(playthrough))
      return
    }
    updatePlaythrough.mutate(changes, { onSuccess: (saved) => navigate(homeOf(saved)) })
  }

  function cancelDelete() {
    setIsConfirming(false)
    deletePlaythrough.reset()
  }

  const noteCount = playthrough.notes.length

  return (
    <>
      <PlaythroughForm
        initialValues={initialValues}
        submitLabel="Save changes"
        isSaving={updatePlaythrough.isPending}
        saveError={updatePlaythrough.error}
        cancelTo={homeOf(playthrough)}
        onSubmit={save}
      />

      <div className="mt-10 max-w-xl border-t border-zinc-200 pt-4 dark:border-zinc-800">
        <button type="button" onClick={() => setIsConfirming(true)} className={buttonStyles.danger}>
          Delete playthrough
        </button>
      </div>

      {isConfirming && (
        <ConfirmDialog
          title={`Delete this playthrough of ${playthrough.game.name}?`}
          confirmLabel="Delete"
          isBusy={deletePlaythrough.isPending}
          error={deletePlaythrough.error}
          onCancel={cancelDelete}
          onConfirm={() =>
            deletePlaythrough.mutate(undefined, {
              onSuccess: () => navigate(homeOf(playthrough), { replace: true }),
            })
          }
        >
          This permanently deletes the playthrough
          {noteCount === 1 && ' and its note'}
          {noteCount > 1 && ` and its ${noteCount} notes`}. The game stays in your games. It cannot
          be undone.
        </ConfirmDialog>
      )}
    </>
  )
}
