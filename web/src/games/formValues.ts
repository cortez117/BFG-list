// Converting between a game as the API has it and as a form holds it, and
// checking what was typed. These are plain functions, with no React, so they are easy to test.
import type { Game, GameInput } from '../api/types'
import type { FieldErrors } from '../components/useFieldErrors'
import { checkDuration, joinMinutes, splitMinutes } from '../duration'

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
  return {
    name: game?.name ?? '',
    releaseYear: game?.release_year?.toString() ?? '',
    coverUrl: game?.cover_url ?? '',
    ...splitMinutes(game?.time_to_beat_minutes ?? null),
    genreIds: game?.genres.map((genre) => genre.id) ?? [],
  }
}

/** What to send to the API. An empty input means "unknown", which is null. */
export function toGameInput(values: GameFormValues): GameInput {
  return {
    name: values.name.trim(),
    release_year: values.releaseYear === '' ? null : Number(values.releaseYear),
    cover_url: values.coverUrl.trim() || null,
    time_to_beat_minutes: joinMinutes(values.hours, values.minutes),
    genre_ids: [...values.genreIds].sort((a, b) => a - b),
  }
}

function isWebAddress(text: string): boolean {
  try {
    return ['http:', 'https:'].includes(new URL(text).protocol)
  } catch {
    return false // new URL throws for text that is not an address at all
  }
}

/** What is wrong with the form, using the same limits as the API. */
export function checkGame(values: GameFormValues): FieldErrors {
  const errors: FieldErrors = {}
  if (values.name.trim() === '') errors.name = 'Enter a name.'

  const { releaseYear } = values
  if (releaseYear !== '') {
    const year = Number(releaseYear)
    if (!Number.isInteger(year) || year < 1950 || year > 2100) {
      errors.releaseYear = 'Enter a year from 1950 to 2100.'
    }
  }

  const coverUrl = values.coverUrl.trim()
  if (coverUrl !== '' && !isWebAddress(coverUrl)) {
    errors.coverUrl = 'Enter a web address starting with http:// or https://.'
  }

  Object.assign(errors, checkDuration(values.hours, values.minutes))
  return errors
}
