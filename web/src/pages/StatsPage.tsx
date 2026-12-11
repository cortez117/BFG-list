import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { statsQuery } from '../api/stats'
import type { Stats } from '../api/types'
import { PageHeading } from '../components/PageHeading'
import { Empty, LoadError, Loading } from '../components/StatusMessages'
import { linkStyle } from '../components/styles'
import { formatDuration, formatRating } from '../format'
import { BarTable, estimatedShade, recordedShade } from '../stats/BarTable'

export function StatsPage() {
  return (
    <>
      <PageHeading>Stats</PageHeading>
      <LoadStats />
    </>
  )
}

function LoadStats() {
  const stats = useQuery(statsQuery)

  if (stats.isPending) return <Loading label="Loading stats…" />
  if (stats.isLoadingError) {
    return (
      <LoadError title="Could not load your stats" error={stats.error} onRetry={() => stats.refetch()} />
    )
  }

  const { completed, ratings, time_played: time } = stats.data
  if (completed.total === 0 && ratings.count === 0 && time.total.minutes === 0) {
    return (
      <Empty>
        Nothing to count yet. Stats come from playthroughs that are completed, rated, or have a time
        played.{' '}
        <Link to="/" className={linkStyle}>
          See your playthroughs
        </Link>
      </Empty>
    )
  }
  return <Figures stats={stats.data} />
}

const plural = (count: number, word: string) => `${count} ${word}${count === 1 ? '' : 's'}`

// formatDuration shows "—" for an unknown time, but here nothing means zero.
const duration = (minutes: number) => (minutes === 0 ? '0 h' : formatDuration(minutes))

function Figures({ stats }: { stats: Stats }) {
  const { completed, ratings, time_played: time } = stats

  return (
    <div className="space-y-8">
      <dl className="grid gap-4 sm:grid-cols-3">
        <Tile label="Completed" value={completed.total}>
          Replays count again
        </Tile>
        <Tile label="Average rating" value={formatRating(ratings.average)}>
          {ratings.count === 0 ? 'Nothing rated yet' : `From ${plural(ratings.count, 'rating')}`}
        </Tile>
        <Tile label="Time played" value={duration(time.total.minutes)}>
          {time.total.estimated_minutes === 0
            ? 'All recorded'
            : `${duration(time.total.estimated_minutes)} of it estimated`}
        </Tile>
      </dl>

      <CompletedByYear completed={completed} />
      <TimeByGenre time={time} />
    </div>
  )
}

// A single headline number. Not everything needs a chart.
function Tile({ label, value, children }: { label: string; value: ReactNode; children: ReactNode }) {
  return (
    <div className="rounded-lg border border-zinc-200 p-4 dark:border-zinc-800">
      <dt className="text-sm text-zinc-500 dark:text-zinc-400">{label}</dt>
      <dd className="text-3xl font-semibold text-zinc-950 dark:text-white">{value}</dd>
      <dd className="text-sm text-zinc-500 dark:text-zinc-400">{children}</dd>
    </div>
  )
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="max-w-2xl">
      <h2 className="mb-2 text-xl font-semibold text-zinc-950 dark:text-white">{title}</h2>
      {children}
    </section>
  )
}

const note = 'mt-2 text-sm text-zinc-500 dark:text-zinc-400'

function CompletedByYear({ completed }: { completed: Stats['completed'] }) {
  const counts = new Map(completed.by_year.map(({ year, count }) => [year, count]))
  // The API leaves out empty years. The chart shows them, so a gap looks like one.
  const bars = []
  if (counts.size > 0) {
    for (let year = Math.min(...counts.keys()); year <= Math.max(...counts.keys()); year++) {
      const count = counts.get(year) ?? 0
      bars.push({ label: String(year), value: count, text: String(count) })
    }
  }

  return (
    <Section title="Completed per year">
      {bars.length > 0 ? (
        <BarTable caption="Playthroughs completed in each year" bars={bars} />
      ) : (
        <Empty>No completion dates yet.</Empty>
      )}
      {completed.undated > 0 && (
        <p className={note}>Not shown: {completed.undated} completed with no completion date.</p>
      )}
    </Section>
  )
}

function TimeByGenre({ time }: { time: Stats['time_played'] }) {
  const bars = time.by_genre.map(({ genre, minutes, estimated_minutes }) => ({
    label: genre?.name ?? 'No genre',
    value: minutes,
    estimated: estimated_minutes,
    text:
      estimated_minutes === 0
        ? duration(minutes)
        : `${duration(minutes)} (${duration(estimated_minutes)} estimated)`,
  }))

  return (
    <Section title="Time played by genre">
      {bars.length > 0 ? (
        <>
          {/* Two shades need a key, so colour is not left to explain itself. */}
          <ul className="mb-2 flex gap-4 text-sm">
            <LegendItem shade={recordedShade}>Recorded</LegendItem>
            <LegendItem shade={estimatedShade}>Estimated</LegendItem>
          </ul>
          <BarTable caption="Time played in each genre" bars={bars} />
          <p className={note}>A game with several genres counts in each of them.</p>
        </>
      ) : (
        <Empty>No time to show yet.</Empty>
      )}
      {time.uncounted_completed > 0 && (
        <p className={note}>
          Not counted: {time.uncounted_completed} completed with no time played and no time to beat.
        </p>
      )}
    </Section>
  )
}

function LegendItem({ shade, children }: { shade: string; children: ReactNode }) {
  return (
    <li className="flex items-center gap-1.5">
      <span className={`size-3 rounded-sm ${shade}`} aria-hidden="true" />
      {children}
    </li>
  )
}
