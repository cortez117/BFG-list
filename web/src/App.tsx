import { Route, Routes } from 'react-router'
import { Layout } from './components/Layout'
import { GamesPage } from './pages/GamesPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { PlaythroughsPage } from './pages/PlaythroughsPage'

/**
 * Which page each address shows. The router itself is set up by the caller: the
 * real one in main.tsx, an in-memory one in tests.
 */
export function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<PlaythroughsPage />} />
        <Route path="games" element={<GamesPage />} />
        {/* "*" matches any address the routes above did not. */}
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  )
}
