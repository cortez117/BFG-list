// Converting between a game as the API has it and as a form holds it. These are
// plain functions, with no React, so they are easy to test.
import type { Game, GameInput } from '../api/types'

/** What the game form holds. Inputs work with text, even for numbers. */
export interface GameFormValues {
  name: string
  releaseYear: string
  coverUrl: string
  /** Time to beat is typed as hours and minutes, and sent as minutes. */
  hours: string
  minutes: string
  genreIds: number[]
}

/** The values a form starts with: a game's, or blanks for a new one. */
export function toFormValues(game?: Game): GameFormValues {
  const timeToBeat = game?.time_to_beat_minutes ?? null
  return {
    name: game?.name ?? '',
    releaseYear: game?.release_year?.toString() ?? '',
    coverUrl: game?.cover_url ?? '',
    hours: timeToBeat === null ? '' : String(Math.floor(timeToBeat / 60)),
    minutes: timeToBeat === null ? '' : String(timeToBeat % 60),
    genreIds: game?.genres.map((genre) => genre.id) ?? [],
  }
}

/** What to send to the API. An empty input means "unknown", which is null. */
export function toGameInput(values: GameFormValues): GameInput {
  const hasTimeToBeat = values.hours !== '' || values.minutes !== ''
  return {
    name: values.name.trim(),
    release_year: values.releaseYear === '' ? null : Number(values.releaseYear),
    cover_url: values.coverUrl.trim() || null,
    // Number('') is 0, so a blank half counts as nothing.
    time_to_beat_minutes: hasTimeToBeat ? Number(values.hours) * 60 + Number(values.minutes) : null,
    genre_ids: [...values.genreIds].sort((a, b) => a - b),
  }
}

/**
 * The fields that differ, which is all an update should send. The API marks any
 * time to beat it receives as entered by hand, so sending an unchanged one would
 * wrongly relabel a value that came from IGDB.
 */
export function changedFields(before: GameInput, after: GameInput): Partial<GameInput> {
  const changed = Object.entries(after).filter(
    // Comparing as JSON also handles the list of genre ids.
    ([key, value]) => JSON.stringify(value) !== JSON.stringify(before[key as keyof GameInput]),
  )
  return Object.fromEntries(changed)
}
