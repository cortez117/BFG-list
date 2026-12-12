import { useQuery } from '@tanstack/react-query'
import { Link, NavLink, Outlet, useLocation, useMatch } from 'react-router'
import { meQuery, useLogOut } from '../api/session'
import { ErrorBoundary } from './ErrorBoundary'
import { buttonStyles } from './styles'

function navLinkClass(isActive: boolean) {
  const base = 'rounded-md px-3 py-1.5 text-sm font-medium'
  return isActive
    ? `${base} bg-violet-100 text-violet-900 dark:bg-violet-950 dark:text-violet-200`
    : `${base} hover:bg-zinc-100 dark:hover:bg-zinc-800`
}

/** The frame around every page: a header, then the current page in <Outlet />. */
export function Layout() {
  // Pages for one playthrough live under /playthroughs, not under "/".
  const onPlaythroughPage = useMatch('/playthroughs/*') !== null
  const { pathname } = useLocation()
  const me = useQuery(meQuery)
  const logOut = useLogOut()

  return (
    <div className="mx-auto max-w-5xl px-4">
      <header className="flex items-center gap-6 border-b border-zinc-200 py-4 dark:border-zinc-800">
        <Link to="/" className="text-xl font-bold text-violet-700 dark:text-violet-400">
          BFG
        </Link>
        <nav aria-label="Main" className="flex gap-1">
          {/* NavLink knows whether it points at the current page. "end" stops "/"
              counting as active on every page below it. */}
          <NavLink
            to="/"
            end
            className={({ isActive }) => navLinkClass(isActive || onPlaythroughPage)}
          >
            Playthroughs
          </NavLink>
          <NavLink to="/games" className={({ isActive }) => navLinkClass(isActive)}>
            Games
          </NavLink>
          <NavLink to="/stats" className={({ isActive }) => navLinkClass(isActive)}>
            Stats
          </NavLink>
        </nav>
        <div className="ml-auto flex items-center gap-3 text-sm">
          {me.data && <span>{me.data.username}</span>}
          <button
            type="button"
            disabled={logOut.isPending}
            onClick={() => logOut.mutate()}
            className={buttonStyles.secondary}
          >
            Log out
          </button>
        </div>
      </header>
      <main className="py-6">
        {/* A new key makes React start a new boundary, so moving to another
            page leaves a crash behind. */}
        <ErrorBoundary key={pathname}>
          <Outlet />
        </ErrorBoundary>
      </main>
    </div>
  )
}
