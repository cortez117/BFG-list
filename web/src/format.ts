/** Shown in place of a value that is not known. */
export const unknownValue = '—'

/** Turns minutes into text such as "40 h 30 min". */
export function formatDuration(minutes: number | null): string {
  if (minutes === null) return unknownValue

  const hours = Math.floor(minutes / 60)
  const rest = minutes % 60
  if (hours === 0) return `${rest} min`
  if (rest === 0) return `${hours} h`
  return `${hours} h ${rest} min`
}
