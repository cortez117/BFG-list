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

export interface Platform {
  id: number
  name: string
}

// "as const" keeps the exact strings, so the Status type can be made from them.
export const statuses = ['backlog', 'playing', 'completed', 'dropped'] as const
export type Status = (typeof statuses)[number] // 'backlog' | 'playing' | ...

export interface Playthrough {
  id: number
  status: Status
  platform: Platform | null
  /** A date such as "2026-09-01", with no time of day. */
  started_on: string | null
  completed_on: string | null
  rating: number | null
  final_thoughts: string | null
  /** The time played, as the player wrote it down. */
  minutes_played: number | null
  /** The API's guess, filled in only when minutes_played is null. */
  estimated_minutes_played: number | null
  game: Game
}

/** A playthrough as it appears in the list. */
export interface PlaythroughSummary extends Playthrough {
  notes_count: number
}

export interface Note {
  id: number
  noted_at: string
  body: string
}

/** The parts of a note that can be sent to the API. */
export interface NoteInput {
  body: string
  /** A moment in time such as "2026-09-03T21:10:00Z". Left out, a new note is dated now. */
  noted_at?: string
}

/** A single playthrough, with its notes. */
export interface PlaythroughDetail extends Playthrough {
  notes: Note[]
}

/** The parts of a playthrough that can be sent to the API. */
export interface PlaythroughInput {
  game_id: number
  platform_id: number | null
  status: Status
  started_on: string | null
  completed_on: string | null
  rating: number | null
  final_thoughts: string | null
  minutes_played: number | null
}

/** The parts of a game that can be sent to the API. */
export interface GameInput {
  name: string
  release_year: number | null
  cover_url: string | null
  time_to_beat_minutes: number | null
  genre_ids: number[]
}

/** A length of time, and how much of it is estimated rather than recorded. */
export interface PlayTime {
  minutes: number
  estimated_minutes: number
}

/** The figures over all playthroughs. */
export interface Stats {
  completed: { total: number; by_year: { year: number; count: number }[]; undated: number }
  ratings: { average: number | null; count: number }
  time_played: {
    total: PlayTime
    uncounted_completed: number
    /** Most time first. A null genre stands for games that have none. */
    by_genre: (PlayTime & { genre: Genre | null })[]
  }
}

/** One match from a search of IGDB. */
export interface IgdbResult {
  igdb_id: number
  name: string
  release_year: number | null
  cover_url: string | null
  /** The id in our catalog, or null if we do not have it yet. */
  game_id: number | null
}

/** Who is logged in. */
export interface User {
  id: number
  username: string
}

/** What signing up and logging in send. */
export interface Credentials {
  username: string
  password: string
}
