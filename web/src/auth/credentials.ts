// What a username and password may be. These are the API's limits, checked here
// first so the person sees the problem at once. The API checks again.
import type { FieldErrors } from '../components/useFieldErrors'

const usernamePattern = /^[A-Za-z0-9_.-]+$/
const minUsername = 3
const maxUsername = 30
const minPassword = 8
/** bcrypt, which hashes the passwords, reads only this many bytes. */
const maxPasswordBytes = 72

/** What a sign-up form is checked for. A login only needs both filled in. */
export function checkSignUp(username: string, password: string): FieldErrors {
  const errors: FieldErrors = {}
  const name = username.trim()
  if (name.length < minUsername || name.length > maxUsername) {
    errors.username = `Use ${minUsername} to ${maxUsername} characters.`
  } else if (!usernamePattern.test(name)) {
    errors.username = 'Use only letters, digits, dots, dashes and underscores.'
  }
  const bytes = new TextEncoder().encode(password).length
  if (bytes < minPassword) errors.password = `Use at least ${minPassword} characters.`
  else if (bytes > maxPasswordBytes) errors.password = 'That is too long. Use at most 72 bytes.'
  return errors
}

export function checkLogIn(username: string, password: string): FieldErrors {
  const errors: FieldErrors = {}
  if (username.trim() === '') errors.username = 'Enter your username.'
  if (password === '') errors.password = 'Enter your password.'
  return errors
}
