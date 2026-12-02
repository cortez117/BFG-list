import type { ReactNode } from 'react'

/**
 * A form control with its label. Putting the control inside the <label> connects
 * the two: clicking the text focuses the control, and screen readers read it.
 */
export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="block">
      <span className="text-sm font-medium">{label}</span>
      {children}
    </label>
  )
}
