import { Link, NavLink, Outlet } from 'react-router'

// NavLink knows whether it points at the current page.
function navLinkClass({ isActive }: { isActive: boolean }) {
  const base = 'rounded-md px-3 py-1.5 text-sm font-medium'
  return isActive
    ? `${base} bg-violet-100 text-violet-900 dark:bg-violet-950 dark:text-violet-200`
    : `${base} hover:bg-zinc-100 dark:hover:bg-zinc-800`
}

/** The frame around every page: a header, then the current page in <Outlet />. */
export function Layout() {
  return (
    <div className="mx-auto max-w-5xl px-4">
      <header className="flex items-center gap-6 border-b border-zinc-200 py-4 dark:border-zinc-800">
        <Link to="/" className="text-xl font-bold text-violet-700 dark:text-violet-400">
          BFG
        </Link>
        <nav aria-label="Main" className="flex gap-1">
          {/* "end" stops "/" counting as active on every page below it. */}
          <NavLink to="/" end className={navLinkClass}>
            Playthroughs
          </NavLink>
          <NavLink to="/games" className={navLinkClass}>
            Games
          </NavLink>
        </nav>
      </header>
      <main className="py-6">
        <Outlet />
      </main>
    </div>
  )
}
