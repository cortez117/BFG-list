// Converting between a playthrough as the API has it and as a form holds it.
import type { Playthrough, PlaythroughInput, Status } from '../api/types'

/** What the playthrough form holds. Dropdowns and inputs work with text. */
export interface PlaythroughFormValues {
  gameId: string
  platformId: string
  status: Status
  startedOn: string
  completedOn: string
  rating: string
  finalThoughts: string
}

/** The values a form starts with: a playthrough's, or blanks for a new one. */
export function toFormValues(playthrough?: Playthrough): PlaythroughFormValues {
  return {
    gameId: playthrough?.game.id.toString() ?? '',
    platformId: playthrough?.platform?.id.toString() ?? '',
    status: playthrough?.status ?? 'backlog',
    startedOn: playthrough?.started_on ?? '',
    completedOn: playthrough?.completed_on ?? '',
    rating: playthrough?.rating?.toString() ?? '',
    finalThoughts: playthrough?.final_thoughts ?? '',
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
  }
}
