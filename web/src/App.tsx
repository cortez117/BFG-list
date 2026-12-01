import { Route, Routes } from 'react-router'
import { Layout } from './components/Layout'
import { EditGamePage } from './pages/EditGamePage'
import { GamesPage } from './pages/GamesPage'
import { NewGamePage } from './pages/NewGamePage'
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
        <Route path="games/new" element={<NewGamePage />} />
        {/* ":gameId" matches any value, which the page reads with useParams. */}
        <Route path="games/:gameId/edit" element={<EditGamePage />} />
        {/* "*" matches any address the routes above did not. */}
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  )
}
