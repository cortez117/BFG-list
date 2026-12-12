import { useState, type FormEvent } from 'react'
import type { Credentials } from '../api/types'
import { Field } from '../components/Field'
import { SaveError } from '../components/StatusMessages'
import { buttonStyles, inputStyle } from '../components/styles'
import { useFieldErrors } from '../components/useFieldErrors'
import { checkLogIn, checkSignUp } from './credentials'

interface CredentialsFormProps {
  /** Signing up is checked against the API's limits; logging in is not. */
  mode: 'login' | 'signup'
  submitLabel: string
  isSaving: boolean
  saveError: Error | null
  onSubmit: (credentials: Credentials) => void
}

/** The username and password form of both the login and the sign-up page. */
export function CredentialsForm({ mode, submitLabel, isSaving, saveError, onSubmit }: CredentialsFormProps) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const { errors, check, clear } = useFieldErrors()
  const signingUp = mode === 'signup'

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const found = signingUp ? checkSignUp(username, password) : checkLogIn(username, password)
    if (check(event.currentTarget, found)) onSubmit({ username: username.trim(), password })
  }

  return (
    <form onSubmit={handleSubmit} noValidate className="max-w-sm space-y-4">
      <Field label="Username" error={errors.username}>
        <input
          name="username"
          type="text"
          autoComplete="username"
          autoCapitalize="none"
          spellCheck={false}
          value={username}
          onChange={(event) => {
            setUsername(event.target.value)
            clear('username')
          }}
          className={inputStyle}
        />
      </Field>
      <Field label="Password" error={errors.password}>
        <input
          name="password"
          type="password"
          // Tells a password manager whether to fill in a saved password or offer a new one.
          autoComplete={signingUp ? 'new-password' : 'current-password'}
          value={password}
          onChange={(event) => {
            setPassword(event.target.value)
            clear('password')
          }}
          className={inputStyle}
        />
      </Field>
      {signingUp && (
        <p className="text-sm text-zinc-500 dark:text-zinc-400">
          A username is 3 to 30 letters, digits, dots, dashes or underscores. A password is at
          least 8 characters.
        </p>
      )}
      {saveError && <SaveError title={`Could not ${signingUp ? 'sign up' : 'log in'}`} error={saveError} />}
      <button type="submit" disabled={isSaving} className={buttonStyles.primary}>
        {isSaving ? 'Please wait…' : submitLabel}
      </button>
    </form>
  )
}
