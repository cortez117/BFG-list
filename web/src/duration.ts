// A length of time is typed as hours and minutes, and sent to the API as minutes.

/** The text for the two inputs. Both are blank if the time is not known. */
export function splitMinutes(total: number | null): { hours: string; minutes: string } {
  if (total === null) return { hours: '', minutes: '' }
  return { hours: String(Math.floor(total / 60)), minutes: String(total % 60) }
}

/** The reverse. Number('') is 0, so a blank half counts as nothing. */
export function joinMinutes(hours: string, minutes: string): number | null {
  if (hours === '' && minutes === '') return null
  return Number(hours) * 60 + Number(minutes)
}

const isWholeNumber = (text: string) => Number.isInteger(Number(text)) && Number(text) >= 0

/** What is wrong with the two inputs, using the same limits as the API. */
export function checkDuration(hours: string, minutes: string): { hours?: string; minutes?: string } {
  const errors: { hours?: string; minutes?: string } = {}
  if (!isWholeNumber(hours)) errors.hours = 'Enter a whole number of hours.'
  if (!isWholeNumber(minutes) || Number(minutes) > 59) errors.minutes = 'Enter minutes from 0 to 59.'
  if (errors.hours || errors.minutes) return errors

  const total = joinMinutes(hours, minutes)
  if (total === 0) errors.hours = 'Enter more than zero, or leave both empty.'
  else if (total !== null && total > 1_000_000) errors.hours = 'The most is 16,666 hours.'
  return errors
}
