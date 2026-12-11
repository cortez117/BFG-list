// Sample API data shared by the tests.
import type { Game, Genre, IgdbResult, Platform, PlaythroughDetail, PlaythroughSummary } from '../api/types'

export const platforms: Platform[] = [
  { id: 2, name: 'Mac' },
  { id: 1, name: 'PC' },
]

export const genres: Genre[] = [
  { id: 1, name: 'Adventure' },
  { id: 4, name: 'Fighting' },
  { id: 12, name: 'Puzzle' },
]

/** A game with every detail filled in. */
export const fullGame: Game = {
  id: 1,
  igdb_id: null,
  name: 'Example Game',
  cover_url: 'https://example.com/cover.jpg',
  release_year: 2025,
  genres: [genres[0], genres[2]],
  time_to_beat_minutes: 2430,
  time_to_beat_source: 'manual',
}

/** A game with only a name. */
export const bareGame: Game = {
  id: 2,
  igdb_id: null,
  name: 'Mystery Game',
  cover_url: null,
  release_year: null,
  genres: [],
  time_to_beat_minutes: null,
  time_to_beat_source: null,
}

/** A completed playthrough in the list; pass only what a test cares about. */
export function summary(changes: Partial<PlaythroughSummary> = {}): PlaythroughSummary {
  return {
    id: 1,
    status: 'completed',
    platform: platforms[1],
    started_on: '2026-09-01',
    completed_on: '2026-10-15',
    rating: 9,
    final_thoughts: 'Great.',
    minutes_played: null,
    estimated_minutes_played: 2430,
    game: fullGame,
    notes_count: 0,
    ...changes,
  }
}

/** The same playthrough as the API returns it on its own. */
export function detail(changes: Partial<PlaythroughDetail> = {}): PlaythroughDetail {
  const { notes_count: _, ...playthrough } = summary()
  return { ...playthrough, notes: [], ...changes }
}

/** One search result from IGDB, for a game we do not have unless said otherwise. */
export function result(changes: Partial<IgdbResult> = {}): IgdbResult {
  return {
    igdb_id: 100,
    name: 'Found Game',
    release_year: 2017,
    cover_url: 'https://example.com/found.jpg',
    game_id: null,
    ...changes,
  }
}
