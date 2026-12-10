import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router'
import { playthroughQuery } from '../api/playthroughs'
import type { PlaythroughDetail } from '../api/types'
import { Cover } from '../components/Cover'
import { LoadError, Loading } from '../components/StatusMessages'
import { buttonStyles, linkStyle } from '../components/styles'
import { formatDate, formatDuration, formatRating, unknownValue } from '../format'
import { NotesLog } from '../notes/NotesLog'
import { parseId } from '../parseId'
import { statusLabels } from '../playthroughs/statusLabels'
import { useCurrentYear } from '../playthroughs/useCurrentYear'
import { homePath } from '../playthroughs/years'
import { NotFoundPage } from './NotFoundPage'

export function PlaythroughPage() {
  const id = parseId(useParams().playthroughId)
  if (id === null) return <NotFoundPage />

  return <LoadPlaythrough key={id} id={id} />
}

function LoadPlaythrough({ id }: { id: number }) {
  const playthrough = useQuery(playthroughQuery(id))

  if (playthrough.isPending) return <Loading label="Loading playthrough…" />
  if (playthrough.isLoadingError) {
    return (
      <LoadError
        title="Could not load the playthrough"
        error={playthrough.error}
        onRetry={() => playthrough.refetch()}
      />
    )
  }
  return <Playthrough playthrough={playthrough.data} />
}

function Playthrough({ playthrough }: { playthrough: PlaythroughDetail }) {
  const currentYear = useCurrentYear()
  const { game } = playthrough

  return (
    <>
      <p className="mb-2 text-sm">
        <Link to={homePath(playthrough, currentYear)} className={linkStyle}>
          ← All playthroughs
        </Link>
      </p>
      <div className="flex items-start justify-between gap-4">
        <div className="flex items-center gap-4">
          <Cover url={game.cover_url} className="h-32 w-24" />
          <h1 className="text-3xl font-semibold text-zinc-950 dark:text-white">{game.name}</h1>
        </div>
        <Link to={`/playthroughs/${playthrough.id}/edit`} className={buttonStyles.secondary}>
          Edit playthrough
        </Link>
      </div>

      {/* A description list: terms and their values. */}
      <dl className="mt-4 grid max-w-2xl grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-3">
        <Detail label="Platform">{playthrough.platform?.name ?? unknownValue}</Detail>
        <Detail label="Status">{statusLabels[playthrough.status]}</Detail>
        <Detail label="Rating">{formatRating(playthrough.rating)}</Detail>
        <Detail label="Started">{formatDate(playthrough.started_on)}</Detail>
        <Detail label="Completed">{formatDate(playthrough.completed_on)}</Detail>
        <Detail label="Time played">{timePlayed(playthrough)}</Detail>
        <Detail label="Time to beat">{formatDuration(game.time_to_beat_minutes)}</Detail>
        <Detail label="Released">{game.release_year ?? unknownValue}</Detail>
        <Detail label="Genres">
          {game.genres.map((genre) => genre.name).join(', ') || unknownValue}
        </Detail>
      </dl>

      {playthrough.final_thoughts && (
        <section className="mt-6 max-w-2xl">
          <h2 className="mb-1 text-xl font-semibold text-zinc-950 dark:text-white">Final thoughts</h2>
          <p className="whitespace-pre-wrap">{playthrough.final_thoughts}</p>
        </section>
      )}

      <div className="mt-8">
        <NotesLog playthroughId={playthrough.id} notes={playthrough.notes} />
      </div>
    </>
  )
}

// An estimate is labelled, so it is not mistaken for what was recorded.
function timePlayed({ minutes_played, estimated_minutes_played }: PlaythroughDetail): string {
  if (estimated_minutes_played !== null) {
    return `${formatDuration(estimated_minutes_played)} (estimate)`
  }
  return formatDuration(minutes_played)
}

function Detail({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <dt className="text-sm text-zinc-500 dark:text-zinc-400">{label}</dt>
      <dd className="font-medium text-zinc-950 dark:text-white">{children}</dd>
    </div>
  )
}
