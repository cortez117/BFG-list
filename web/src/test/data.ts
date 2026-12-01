// Sample API data shared by the tests.
import type { Game, Genre } from '../api/types'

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
