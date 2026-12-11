import { keepPreviousData, useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { genresQuery, platformsQuery } from '../api/lookups'
import { playthroughsQuery } from '../api/playthroughs'
import { statuses, type PlaythroughSummary } from '../api/types'
import { PageHeading } from '../components/PageHeading'
import { Empty, LoadError, Loading } from '../components/StatusMessages'
import { buttonStyles, inputStyle, linkStyle } from '../components/styles'
import { formatDate, formatDuration, formatRating, unknownValue } from '../format'
import {
  hasFilters,
  listPath,
  noFilters,
  parseListOptions,
  sortClick,
  type ListOptions,
  type SortField,
} from '../playthroughs/listOptions'
import { statusLabels } from '../playthroughs/statusLabels'
import { useCurrentYear } from '../playthroughs/useCurrentYear'
import { isInTab, parseTab, yearTabs, type YearTab } from '../playthroughs/years'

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
  // The year, sorting and filters all live in the address (/?year=2025&sort=rating),
  // not in state, so that reloading, bookmarking and the Back button all work.
  const [searchParams] = useSearchParams()
  const options = parseListOptions(searchParams)
  // keepPreviousData keeps the old list on screen while a new sorting loads, so the
  // page does not flash "Loading" at every click.
  const playthroughs = useQuery({ ...playthroughsQuery(options), placeholderData: keepPreviousData })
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
  const filtered = hasFilters(options)
  if (playthroughs.data.length === 0 && !filtered) {
    return (
      <Empty>
        No playthroughs yet.{' '}
        <Link to="/playthroughs/new" className={linkStyle}>
          Record your first one
        </Link>
      </Empty>
    )
  }

  // These are worked out from the data on every render, so they cannot get out of
  // step with it. Nothing here needs to be state.
  const selected = parseTab(searchParams.get('year'), currentYear)
  const shown = playthroughs.data.filter((p) => isInTab(p, selected, currentYear))

  return (
    <>
      <Filters options={options} searchParams={searchParams} />
      <YearTabs
        tabs={yearTabs(playthroughs.data, selected, currentYear)}
        selected={selected}
        currentYear={currentYear}
        searchParams={searchParams}
      />
      {shown.length > 0 ? (
        <PlaythroughTable playthroughs={shown} options={options} searchParams={searchParams} />
      ) : (
        <Empty>{emptyTabMessage(selected, filtered, playthroughs.data.length)}</Empty>
      )}
    </>
  )
}

// Why the chosen tab is empty. "total" is how many playthroughs there are in all
// the tabs together, after filtering.
function emptyTabMessage(selected: YearTab, filtered: boolean, total: number): string {
  if (filtered && total === 0) return 'No playthroughs match these filters.'
  const matching = filtered ? ' match these filters' : ''
  if (selected === 'none') {
    return filtered
      ? `No undated playthroughs${matching}. Other years have some.`
      : 'Every playthrough has a date.'
  }
  const others = total > 0 ? ' Choose another year above.' : ''
  return `No playthroughs in ${selected}${matching}.${others}`
}

interface FiltersProps {
  options: ListOptions
  searchParams: URLSearchParams
}

// Choosing something changes the address, and the page follows the address.
// listPath changes only what it is given, so the year and sorting stay as they are.
function Filters({ options, searchParams }: FiltersProps) {
  const navigate = useNavigate()
  const platforms = useQuery(platformsQuery)
  const genres = useQuery(genresQuery)
  // An empty choice ("All") removes the filter from the address.
  const choose = (name: string) => (value: string) =>
    navigate(listPath(searchParams, { [name]: value || undefined }))

  return (
    <div role="group" aria-label="Filters" className="mb-4 flex flex-wrap items-end gap-4">
      <FilterSelect label="Status" value={options.status} onChange={choose('status')}>
        {statuses.map((status) => (
          <option key={status} value={status}>
            {statusLabels[status]}
          </option>
        ))}
      </FilterSelect>
      <FilterSelect label="Platform" value={options.platform} onChange={choose('platform')}>
        {platforms.data?.map((platform) => (
          <option key={platform.id} value={platform.id}>
            {platform.name}
          </option>
        ))}
      </FilterSelect>
      <FilterSelect label="Genre" value={options.genre} onChange={choose('genre')}>
        {genres.data?.map((genre) => (
          <option key={genre.id} value={genre.id}>
            {genre.name}
          </option>
        ))}
      </FilterSelect>
      {hasFilters(options) && (
        <Link to={listPath(searchParams, noFilters)} className={`${linkStyle} pb-2`}>
          Clear filters
        </Link>
      )}
    </div>
  )
}

interface FilterSelectProps {
  label: string
  value: string | undefined
  onChange: (value: string) => void
  children: ReactNode
}

function FilterSelect({ label, value, onChange, children }: FilterSelectProps) {
  return (
    <label className="block">
      <span className="text-sm font-medium">{label}</span>
      <select
        value={value ?? ''}
        onChange={(event) => onChange(event.target.value)}
        className={`${inputStyle} mt-1`}
      >
        <option value="">All</option>
        {children}
      </select>
    </label>
  )
}

interface YearTabsProps {
  tabs: YearTab[]
  selected: YearTab
  currentYear: number
  searchParams: URLSearchParams
}

// Each tab is a link, because choosing one changes the address. The current year
// is the plain address, so it has no ?year= at all.
function YearTabs({ tabs, selected, currentYear, searchParams }: YearTabsProps) {
  return (
    <nav
      aria-label="Years"
      className="mb-4 flex flex-wrap gap-1 border-b border-zinc-200 dark:border-zinc-800"
    >
      {tabs.map((tab) => (
        <Link
          key={tab}
          to={listPath(searchParams, { year: tab === currentYear ? undefined : String(tab) })}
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

interface TableProps {
  playthroughs: PlaythroughSummary[]
  options: ListOptions
  searchParams: URLSearchParams
}

function PlaythroughTable({ playthroughs, options, searchParams }: TableProps) {
  const heading = (label: string, field: SortField) => (
    <SortableHeading label={label} field={field} options={options} searchParams={searchParams} />
  )
  const plain = (label: string) => (
    <th scope="col" className="py-2 pr-4 font-medium">
      {label}
    </th>
  )

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left">
        <thead className="border-b border-zinc-300 text-sm text-zinc-500 dark:border-zinc-700 dark:text-zinc-400">
          <tr>
            {heading('Game', 'name')}
            {heading('Platform', 'platform')}
            {heading('Genres', 'genre')}
            {plain('Status')}
            {heading('Started', 'started_on')}
            {heading('Completed', 'completed_on')}
            {heading('Time to beat', 'time_to_beat')}
            {heading('Rating', 'rating')}
            {plain('Notes')}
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
              <td className="py-2 pr-4">
                {p.game.genres.map((genre) => genre.name).join(', ') || unknownValue}
              </td>
              <td className="py-2 pr-4">{statusLabels[p.status]}</td>
              <td className="py-2 pr-4 whitespace-nowrap">{formatDate(p.started_on)}</td>
              <td className="py-2 pr-4 whitespace-nowrap">{formatDate(p.completed_on)}</td>
              <td className="py-2 pr-4 whitespace-nowrap">{formatDuration(p.game.time_to_beat_minutes)}</td>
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

interface SortableHeadingProps {
  label: string
  field: SortField
  options: ListOptions
  searchParams: URLSearchParams
}

// A column heading that is a link: clicking it sorts by the column, and clicking
// again turns the order around. aria-sort tells screen readers which column is sorted.
function SortableHeading({ label, field, options, searchParams }: SortableHeadingProps) {
  const sorted = options.sort === field
  return (
    <th
      scope="col"
      aria-sort={sorted ? (options.order === 'asc' ? 'ascending' : 'descending') : undefined}
      className="py-2 pr-4 font-medium"
    >
      <Link
        to={listPath(searchParams, sortClick(options, field))}
        className={`whitespace-nowrap hover:text-zinc-950 dark:hover:text-white ${sorted ? 'text-zinc-950 dark:text-white' : ''}`}
      >
        {label}
        {/* The arrow is only decoration: aria-sort already says it. */}
        <span aria-hidden="true">{sorted ? (options.order === 'asc' ? ' ▲' : ' ▼') : ''}</span>
      </Link>
    </th>
  )
}
