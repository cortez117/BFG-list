// Converting between a game as the API has it and as a form holds it, and
// checking what was typed. These are plain functions, with no React, so they are easy to test.
import type { Game, GameInput } from '../api/types'
import type { FieldErrors } from '../components/useFieldErrors'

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

const isWholeNumber = (text: string) => Number.isInteger(Number(text)) && Number(text) >= 0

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

  const { releaseYear, hours, minutes } = values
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

  if (!isWholeNumber(hours)) errors.hours = 'Enter a whole number of hours.'
  if (!isWholeNumber(minutes) || Number(minutes) > 59) errors.minutes = 'Enter minutes from 0 to 59.'
  if (!errors.hours && !errors.minutes && (hours !== '' || minutes !== '')) {
    const total = Number(hours) * 60 + Number(minutes)
    if (total === 0) errors.hours = 'Enter more than zero, or leave both empty.'
    else if (total > 1_000_000) errors.hours = 'The most is 16,666 hours.'
  }
  return errors
}
