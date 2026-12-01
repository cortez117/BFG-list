import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router'
import { playthroughsQuery } from '../api/playthroughs'
import type { PlaythroughSummary } from '../api/types'
import { PageHeading } from '../components/PageHeading'
import { Empty, LoadError, Loading } from '../components/StatusMessages'
import { buttonStyles, linkStyle } from '../components/styles'
import { formatDate, formatRating, unknownValue } from '../format'
import { statusLabels } from '../playthroughs/statusLabels'
import { useCurrentYear } from '../playthroughs/useCurrentYear'
import { isInTab, parseTab, tabPath, yearTabs, type YearTab } from '../playthroughs/years'

export function PlaythroughsPage() {
  return (
    <>
      <div className="flex items-start justify-between gap-4">
        <PageHeading>Playthroughs</PageHeading>
        <Link to="/playthroughs/new" className={buttonStyles.primary}>
          Add playthrough
        </Link>
      </div>
      <PlaythroughsByYear />
    </>
  )
}

function PlaythroughsByYear() {
  const playthroughs = useQuery(playthroughsQuery)
  // The chosen year lives in the address (/?year=2025), not in state, so that
  // reloading, bookmarking and the Back button all work.
  const [searchParams] = useSearchParams()
  // Hooks like these come before any "return": React needs the same ones to run
  // in the same order on every render.
  const currentYear = useCurrentYear()

  if (playthroughs.isPending) return <Loading label="Loading playthroughs…" />
  if (playthroughs.isLoadingError) {
    return (
      <LoadError
        title="Could not load your playthroughs"
        error={playthroughs.error}
        onRetry={() => playthroughs.refetch()}
      />
    )
  }
  if (playthroughs.data.length === 0) return <Empty>No playthroughs yet.</Empty>

  // These are worked out from the data on every render, so they cannot get out of
  // step with it. Nothing here needs to be state.
  const selected = parseTab(searchParams.get('year'), currentYear)
  const shown = playthroughs.data.filter((p) => isInTab(p, selected, currentYear))

  return (
    <>
      <YearTabs
        tabs={yearTabs(playthroughs.data, selected, currentYear)}
        selected={selected}
        currentYear={currentYear}
      />
      {shown.length > 0 ? (
        <PlaythroughTable playthroughs={shown} />
      ) : (
        <Empty>
          {selected === 'none'
            ? 'Every playthrough has a date.'
            : `No playthroughs in ${selected}.`}
        </Empty>
      )}
    </>
  )
}

interface YearTabsProps {
  tabs: YearTab[]
  selected: YearTab
  currentYear: number
}

// Each tab is a link, because choosing one changes the address.
function YearTabs({ tabs, selected, currentYear }: YearTabsProps) {
  return (
    <nav
      aria-label="Years"
      className="mb-4 flex flex-wrap gap-1 border-b border-zinc-200 dark:border-zinc-800"
    >
      {tabs.map((tab) => (
        <Link
          key={tab}
          to={tabPath(tab, currentYear)}
          aria-current={tab === selected ? 'page' : undefined}
          className={`-mb-px border-b-2 px-3 py-2 text-sm font-medium ${
            tab === selected
              ? 'border-violet-700 text-violet-800 dark:border-violet-400 dark:text-violet-300'
              : 'border-transparent hover:border-zinc-400'
          }`}
        >
          {tab === 'none' ? 'No date' : tab}
        </Link>
      ))}
    </nav>
  )
}

function PlaythroughTable({ playthroughs }: { playthroughs: PlaythroughSummary[] }) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left">
        <thead className="border-b border-zinc-300 text-sm text-zinc-500 dark:border-zinc-700 dark:text-zinc-400">
          <tr>
            <th scope="col" className="py-2 pr-4 font-medium">Game</th>
            <th scope="col" className="py-2 pr-4 font-medium">Platform</th>
            <th scope="col" className="py-2 pr-4 font-medium">Status</th>
            <th scope="col" className="py-2 pr-4 font-medium">Started</th>
            <th scope="col" className="py-2 pr-4 font-medium">Completed</th>
            <th scope="col" className="py-2 pr-4 font-medium">Rating</th>
            <th scope="col" className="py-2 pr-4 font-medium">Notes</th>
            <th scope="col" className="py-2 font-medium">
              <span className="sr-only">Actions</span>
            </th>
          </tr>
        </thead>
        <tbody className="divide-y divide-zinc-200 dark:divide-zinc-800">
          {playthroughs.map((p) => (
            <tr key={p.id}>
              <td className="py-2 pr-4 font-medium">
                <Link to={`/playthroughs/${p.id}`} className="text-zinc-950 hover:underline dark:text-white">
                  {p.game.name}
                </Link>
              </td>
              <td className="py-2 pr-4">{p.platform?.name ?? unknownValue}</td>
              <td className="py-2 pr-4">{statusLabels[p.status]}</td>
              <td className="py-2 pr-4 whitespace-nowrap">{formatDate(p.started_on)}</td>
              <td className="py-2 pr-4 whitespace-nowrap">{formatDate(p.completed_on)}</td>
              <td className="py-2 pr-4">{formatRating(p.rating)}</td>
              <td className="py-2 pr-4">{p.notes_count}</td>
              <td className="py-2 text-right">
                <Link
                  to={`/playthroughs/${p.id}/edit`}
                  aria-label={`Edit ${p.game.name}`}
                  className={linkStyle}
                >
                  Edit
                </Link>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
