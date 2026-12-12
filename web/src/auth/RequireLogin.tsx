import { useQuery } from '@tanstack/react-query'
import { Navigate, Outlet } from 'react-router'
import { meQuery } from '../api/session'
import { LoadError, Loading } from '../components/StatusMessages'

/**
 * A "layout route" with no markup of its own: it shows the pages inside it for a
 * logged-in user, and sends anyone else to the login page.
 */
export function RequireLogin() {
  const me = useQuery(meQuery)

  if (me.isPending) return <Loading label="Checking your login…" />
  if (me.isError) {
    return <LoadError title="Could not check your login" error={me.error} onRetry={() => me.refetch()} />
  }
  if (me.data === null) return <Navigate to="/login" replace />
  return <Outlet />
}
