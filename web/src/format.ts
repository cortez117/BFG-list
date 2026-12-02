/** Shown in place of a value that is not known. */
export const unknownValue = '—'

/**
 * Turns "2026-09-01" into the reader's usual way of writing a date. The locale is
 * only given by tests; normally the browser's is used.
 */
export function formatDate(date: string | null, locale?: string): string {
  if (date === null) return unknownValue

  // A date is not a moment in time. Reading and writing it as UTC stops time
  // zones moving it to the day before or after.
  const format = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' })
  return format.format(new Date(`${date}T00:00:00Z`))
}

/**
 * Turns a moment such as "2026-09-03T21:10:00Z" into a date and time in the
 * reader's time zone. The time zone and locale are only given by tests.
 */
export function formatDateTime(moment: string, locale?: string, timeZone?: string): string {
  const format = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone })
  return format.format(new Date(moment))
}

/** Ratings always show one decimal place, so 9 reads as "9.0". */
export function formatRating(rating: number | null): string {
  return rating === null ? unknownValue : rating.toFixed(1)
}

/** Turns minutes into text such as "40 h 30 min". */
export function formatDuration(minutes: number | null): string {
  if (minutes === null) return unknownValue

  const hours = Math.floor(minutes / 60)
  const rest = minutes % 60
  if (hours === 0) return `${rest} min`
  if (rest === 0) return `${hours} h`
  return `${hours} h ${rest} min`
}
