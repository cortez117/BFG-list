import { useQuery } from '@tanstack/react-query'
import { Navigate, Outlet } from 'react-router'
import { meQuery } from '../api/session'
import { Loading } from '../components/StatusMessages'

/**
 * Wraps the login and sign-up pages. Once someone is logged in, which includes
 * the moment they finish the form, it moves them to the home page, whatever page
 * they were sent from, so no one lands on what the last user was looking at. The
 * pages never navigate themselves: they only change who is logged in.
 */
export function RedirectIfLoggedIn() {
  const me = useQuery(meQuery)

  // If the check failed, show the pages anyway: logging in may still work.
  if (me.isPending) return <Loading label="Checking your login…" />
  if (me.data) return <Navigate to="/" replace />
  return (
    <div className="mx-auto max-w-5xl px-4">
      <header className="border-b border-zinc-200 py-4 dark:border-zinc-800">
        <span className="text-xl font-bold text-violet-700 dark:text-violet-400">BFG</span>
      </header>
      <main className="py-6">
        <Outlet />
      </main>
    </div>
  )
}
