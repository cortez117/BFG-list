import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { gamesQuery } from '../api/games'
import type { Game } from '../api/types'
import { Cover } from '../components/Cover'
import { PageHeading } from '../components/PageHeading'
import { Empty, LoadError, Loading } from '../components/StatusMessages'
import { buttonStyles, linkStyle } from '../components/styles'
import { formatDuration, unknownValue } from '../format'

export function GamesPage() {
  return (
    <>
      <div className="flex items-start justify-between gap-4">
        <PageHeading>Games</PageHeading>
        <Link to="/games/new" className={buttonStyles.primary}>
          Add game
        </Link>
      </div>
      <GameList />
    </>
  )
}

// Handles each state of the request in turn, so GameTable only ever sees games.
function GameList() {
  const games = useQuery(gamesQuery)

  if (games.isPending) return <Loading label="Loading games…" />
  // Only a failed first load. If a later refresh fails, keep showing the old list.
  if (games.isLoadingError) {
    return (
      <LoadError title="Could not load your games" error={games.error} onRetry={() => games.refetch()} />
    )
  }
  if (games.data.length === 0) {
    return (
      <Empty>
        No games yet.{' '}
        <Link to="/games/new" className={linkStyle}>
          Add your first game
        </Link>
      </Empty>
    )
  }
  return <GameTable games={games.data} />
}

function GameTable({ games }: { games: Game[] }) {
  return (
    // Lets a wide table scroll sideways on a narrow screen.
    <div className="overflow-x-auto">
      <table className="w-full text-left">
        <thead className="border-b border-zinc-300 text-sm text-zinc-500 dark:border-zinc-700 dark:text-zinc-400">
          <tr>
            <th scope="col" className="py-2 pr-4 font-medium">Name</th>
            <th scope="col" className="py-2 pr-4 font-medium">Released</th>
            <th scope="col" className="py-2 pr-4 font-medium">Genres</th>
            <th scope="col" className="py-2 pr-4 font-medium">Time to beat</th>
            <th scope="col" className="py-2 font-medium">
              {/* Hidden on screen, but still read out by screen readers. */}
              <span className="sr-only">Actions</span>
            </th>
          </tr>
        </thead>
        <tbody className="divide-y divide-zinc-200 dark:divide-zinc-800">
          {games.map((game) => (
            // The key lets React match rows to games when the list changes.
            <tr key={game.id}>
              <td className="py-2 pr-4 font-medium text-zinc-950 dark:text-white">
                <div className="flex items-center gap-3">
                  <Cover url={game.cover_url} />
                  {game.name}
                </div>
              </td>
              <td className="py-2 pr-4">{game.release_year ?? unknownValue}</td>
              <td className="py-2 pr-4">
                {game.genres.map((genre) => genre.name).join(', ') || unknownValue}
              </td>
              <td className="py-2 pr-4 whitespace-nowrap">
                {formatDuration(game.time_to_beat_minutes)}
              </td>
              <td className="py-2 text-right">
                {/* The label tells links apart when read aloud, as all say "Edit". */}
                <Link
                  to={`/games/${game.id}/edit`}
                  aria-label={`Edit ${game.name}`}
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
