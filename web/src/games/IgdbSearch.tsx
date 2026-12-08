import { useQuery } from '@tanstack/react-query'
import { useState, type KeyboardEvent } from 'react'
import { igdbSearchQuery } from '../api/igdb'
import type { IgdbResult } from '../api/types'
import { Cover } from '../components/Cover'
import { Field } from '../components/Field'
import { Empty, LoadError, Loading } from '../components/StatusMessages'
import { buttonStyles, inputStyle } from '../components/styles'

interface IgdbSearchProps {
  /** Called when a result is chosen. */
  onPick: (result: IgdbResult) => void
  pickLabel: string
  /** True while the chosen game is being added. */
  isBusy: boolean
}

/**
 * A search box for IGDB with its results. It is not a <form>, so that it can sit
 * inside one: HTML does not allow a form within a form.
 */
export function IgdbSearch({ onPick, pickLabel, isBusy }: IgdbSearchProps) {
  // What is in the box, and what was last searched for. Searching only on request,
  // not at every key press, spares IGDB's limit of four requests a second.
  const [typed, setTyped] = useState('')
  const [searched, setSearched] = useState('')
  const results = useQuery(igdbSearchQuery(searched))

  function search() {
    const text = typed.trim()
    // Searching for the same text again retries, for example after a failure.
    if (text === searched && text !== '') results.refetch()
    setSearched(text)
  }

  function searchOnEnter(event: KeyboardEvent) {
    if (event.key !== 'Enter') return
    event.preventDefault() // do not submit a form around us
    search()
  }

  return (
    <div className="space-y-3">
      <div className="flex items-end gap-2">
        <div className="grow">
          <Field label="Search IGDB">
            <input
              type="search"
              maxLength={100}
              value={typed}
              onChange={(event) => setTyped(event.target.value)}
              onKeyDown={searchOnEnter}
              className={inputStyle}
            />
          </Field>
        </div>
        <button type="button" onClick={search} className={buttonStyles.secondary}>
          Search
        </button>
      </div>

      {searched === '' ? null : results.isPending ? (
        <Loading label="Searching…" />
      ) : results.isError ? (
        <LoadError title="Search failed" error={results.error} onRetry={() => results.refetch()} />
      ) : results.data.length === 0 ? (
        <Empty>Nothing on IGDB matches “{searched}”.</Empty>
      ) : (
        <ul aria-label="Search results" className="divide-y divide-zinc-200 dark:divide-zinc-800">
          {results.data.map((result) => (
            <li key={result.igdb_id} className="flex items-center gap-3 py-2">
              <Cover url={result.cover_url} />
              <div className="grow">
                <p className="font-medium text-zinc-950 dark:text-white">{result.name}</p>
                <p className="text-sm text-zinc-500 dark:text-zinc-400">
                  {result.release_year ?? 'No release year'}
                  {result.game_id !== null && ' · In your games'}
                </p>
              </div>
              <button
                type="button"
                disabled={isBusy}
                onClick={() => onPick(result)}
                aria-label={`${pickLabel} ${result.name}`}
                className={buttonStyles.secondary}
              >
                {pickLabel}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
