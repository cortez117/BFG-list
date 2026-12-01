// These describe the JSON that tracker-service sends (docs/SPEC.md section 5).
// TypeScript cannot check them against the server, so change them together with
// the Go structs in services/tracker/internal/store.

export interface Genre {
  id: number
  name: string
}

export interface Game {
  id: number
  igdb_id: number | null
  name: string
  cover_url: string | null
  release_year: number | null
  genres: Genre[]
  time_to_beat_minutes: number | null
  time_to_beat_source: 'igdb' | 'manual' | null
}

/** The parts of a game that can be sent to the API. */
export interface GameInput {
  name: string
  release_year: number | null
  cover_url: string | null
  time_to_beat_minutes: number | null
  genre_ids: number[]
}
