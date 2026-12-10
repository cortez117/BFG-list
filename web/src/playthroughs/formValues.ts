// Converting between a playthrough as the API has it and as a form holds it, and
// checking what was typed.
import type { Playthrough, PlaythroughInput, Status } from '../api/types'
import type { FieldErrors } from '../components/useFieldErrors'
import { checkDuration, joinMinutes, splitMinutes } from '../duration'

/** What the playthrough form holds. Dropdowns and inputs work with text. */
export interface PlaythroughFormValues {
  gameId: string
  platformId: string
  status: Status
  startedOn: string
  completedOn: string
  rating: string
  finalThoughts: string
  playedHours: string
  playedMinutes: string
}

/** The values a form starts with: a playthrough's, or blanks for a new one. */
export function toFormValues(playthrough?: Playthrough): PlaythroughFormValues {
  const played = splitMinutes(playthrough?.minutes_played ?? null)
  return {
    gameId: playthrough?.game.id.toString() ?? '',
    platformId: playthrough?.platform?.id.toString() ?? '',
    status: playthrough?.status ?? 'backlog',
    startedOn: playthrough?.started_on ?? '',
    completedOn: playthrough?.completed_on ?? '',
    rating: playthrough?.rating?.toString() ?? '',
    finalThoughts: playthrough?.final_thoughts ?? '',
    playedHours: played.hours,
    playedMinutes: played.minutes,
  }
}

/** What to send to the API. An empty input means "not set", which is null. */
export function toPlaythroughInput(values: PlaythroughFormValues): PlaythroughInput {
  return {
    // The form requires a game, so this is never empty when it is submitted.
    game_id: Number(values.gameId),
    platform_id: values.platformId === '' ? null : Number(values.platformId),
    status: values.status,
    started_on: values.startedOn || null,
    completed_on: values.completedOn || null,
    // Compare with '' because a rating of 0 is a real rating.
    rating: values.rating === '' ? null : Number(values.rating),
    final_thoughts: values.finalThoughts.trim() || null,
    minutes_played: joinMinutes(values.playedHours, values.playedMinutes),
  }
}

// A date input writes years past 9999 too, so compare the year as a number.
function yearInRange(date: string): boolean {
  const year = Number(date.split('-')[0])
  return year >= 1950 && year <= 2100
}

/** What is wrong with the form, using the same limits as the API. */
export function checkPlaythrough(values: PlaythroughFormValues): FieldErrors {
  const errors: FieldErrors = {}
  const { gameId, startedOn, completedOn, rating } = values
  if (gameId === '') errors.gameId = 'Choose a game.'

  const yearMessage = 'Enter a date from 1950 to 2100.'
  if (startedOn !== '' && !yearInRange(startedOn)) errors.startedOn = yearMessage
  if (completedOn !== '') {
    if (!yearInRange(completedOn)) errors.completedOn = yearMessage
    // Dates written as "2026-09-01" sort the same way as text and as dates.
    else if (!errors.startedOn && completedOn < startedOn) {
      errors.completedOn = 'This is before the start date.'
    }
  }

  if (rating !== '') {
    const number = Number(rating)
    if (!(number >= 0 && number <= 10)) errors.rating = 'Enter a rating from 0 to 10.'
    // Floating-point numbers are not exact, so allow a tiny difference.
    else if (Math.abs(number * 10 - Math.round(number * 10)) > 1e-9) {
      errors.rating = 'Use at most one decimal place.'
    }
  }

  const played = checkDuration(values.playedHours, values.playedMinutes)
  if (played.hours) errors.playedHours = played.hours
  if (played.minutes) errors.playedMinutes = played.minutes
  return errors
}
