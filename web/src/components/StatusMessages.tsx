// What a page shows when it has no data to display, and why.
import type { ReactNode } from 'react'
import { buttonStyles, errorBox } from './styles'

export function Loading({ label }: { label: string }) {
  // role="status" makes screen readers announce the text.
  return (
    <p role="status" className="text-zinc-500 dark:text-zinc-400">
      {label}
    </p>
  )
}

interface LoadErrorProps {
  title: string
  error: Error
  onRetry: () => void
}

export function LoadError({ title, error, onRetry }: LoadErrorProps) {
  return (
    <div role="alert" className={errorBox}>
      <p className="font-semibold">{title}</p>
      <p>{error.message}</p>
      <button type="button" onClick={onRetry} className={`${buttonStyles.danger} mt-3`}>
        Try again
      </button>
    </div>
  )
}

/** For a change that was not saved. The form or dialog stays, ready to resend. */
export function SaveError({ title, error }: { title: string; error: Error }) {
  return (
    <div role="alert" className={errorBox}>
      <p className="font-semibold">{title}</p>
      <p>{error.message}</p>
    </div>
  )
}

/** For a successful request that returned nothing. */
export function Empty({ children }: { children: ReactNode }) {
  return (
    <p className="rounded-lg border border-dashed border-zinc-300 p-8 text-center text-zinc-500 dark:border-zinc-700 dark:text-zinc-400">
      {children}
    </p>
  )
}
