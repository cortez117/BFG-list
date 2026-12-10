import { useState } from 'react'

/** What is wrong with a form: a message for each bad input, by its name. */
export type FieldErrors = Partial<Record<string, string>>

// A half-typed number or date has an empty value, so it looks like it was left
// blank. Only the input itself knows, through validity.badInput.
const unreadableMessages: Partial<Record<string, string>> = {
  number: 'Enter a number.',
  date: 'Enter a whole date, or leave it empty.',
  'datetime-local': 'Enter both a date and a time, or leave it empty.',
}

/**
 * The error messages of one form. This is a "custom hook": a function that uses
 * React's hooks, so that several forms can share the same stateful behaviour.
 */
export function useFieldErrors() {
  const [errors, setErrors] = useState<FieldErrors>({})

  /**
   * Call on submit with what the form's own checks found. It shows the messages,
   * moves to the first bad input, and returns whether the form can be sent.
   */
  function check(form: HTMLFormElement, found: FieldErrors): boolean {
    const all: FieldErrors = { ...found }
    let first: HTMLInputElement | undefined
    // form.elements lists the inputs in the order they appear on the page.
    for (const input of Array.from(form.elements) as HTMLInputElement[]) {
      if (input.validity.badInput) all[input.name] = unreadableMessages[input.type]
      if (all[input.name]) first ??= input
    }
    setErrors(all)
    first?.focus()
    return first === undefined
  }

  /** Call when an input changes: its old message no longer applies. */
  function clear(...names: string[]) {
    setErrors((current) => {
      const rest = { ...current }
      for (const name of names) delete rest[name]
      return rest
    })
  }

  return { errors, check, clear }
}
