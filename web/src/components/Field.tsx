import { cloneElement, useId, type AriaAttributes, type ReactElement } from 'react'

interface FieldProps {
  label: string
  /** What is wrong with the value, if anything. */
  error?: string
  /** The one input, select or textarea. */
  children: ReactElement<AriaAttributes>
}

/**
 * A form control with its label. Putting the control inside the <label> connects
 * the two: clicking the text focuses the control, and screen readers read it.
 */
export function Field({ label, error, children }: FieldProps) {
  const errorId = useId() // unique on the page, for connecting the two by id
  return (
    <div>
      <label className="block">
        <span className="text-sm font-medium">{label}</span>
        {/* cloneElement copies the control and adds props to the copy. */}
        {error
          ? cloneElement(children, { 'aria-invalid': true, 'aria-describedby': errorId })
          : children}
      </label>
      {/* Outside the label, so the message is not part of the control's name. */}
      {error && (
        <p id={errorId} className="mt-1 text-sm text-red-700 dark:text-red-400">
          {error}
        </p>
      )}
    </div>
  )
}
