import { Route, Routes } from 'react-router'
import { RedirectIfLoggedIn } from './auth/RedirectIfLoggedIn'
import { RequireLogin } from './auth/RequireLogin'
import { Layout } from './components/Layout'
import { EditGamePage } from './pages/EditGamePage'
import { EditPlaythroughPage } from './pages/EditPlaythroughPage'
import { GamesPage } from './pages/GamesPage'
import { LogInPage } from './pages/LogInPage'
import { NewGamePage } from './pages/NewGamePage'
import { NewPlaythroughPage } from './pages/NewPlaythroughPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { PlaythroughPage } from './pages/PlaythroughPage'
import { PlaythroughsPage } from './pages/PlaythroughsPage'
import { SignUpPage } from './pages/SignUpPage'
import { StatsPage } from './pages/StatsPage'

/**
 * Which page each address shows. The router itself is set up by the caller: the
 * real one in main.tsx, an in-memory one in tests.
 */
export function App() {
  return (
    <Routes>
      <Route element={<RedirectIfLoggedIn />}>
        <Route path="login" element={<LogInPage />} />
        <Route path="signup" element={<SignUpPage />} />
      </Route>
      {/* Every other page needs a login. */}
      <Route element={<RequireLogin />}>
        <Route element={<Layout />}>
          <Route index element={<PlaythroughsPage />} />
          <Route path="playthroughs/new" element={<NewPlaythroughPage />} />
          <Route path="playthroughs/:playthroughId" element={<PlaythroughPage />} />
          <Route path="playthroughs/:playthroughId/edit" element={<EditPlaythroughPage />} />
          <Route path="games" element={<GamesPage />} />
          <Route path="games/new" element={<NewGamePage />} />
          {/* ":gameId" matches any value, which the page reads with useParams. */}
          <Route path="games/:gameId/edit" element={<EditGamePage />} />
          <Route path="stats" element={<StatsPage />} />
          {/* "*" matches any address the routes above did not. */}
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Route>
    </Routes>
  )
}
