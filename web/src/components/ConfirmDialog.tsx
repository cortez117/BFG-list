import { useEffect, useId, useRef, type ReactNode } from 'react'
import { SaveError } from './StatusMessages'
import { buttonStyles } from './styles'

interface ConfirmDialogProps {
  title: string
  confirmLabel: string
  /** True while the confirmed action is running. */
  isBusy: boolean
  /** Why the action failed, if it did. */
  error: Error | null
  onConfirm: () => void
  onCancel: () => void
  children: ReactNode
}

/**
 * Asks before doing something that cannot be undone. Render it only while the
 * question is open.
 */
export function ConfirmDialog(props: ConfirmDialogProps) {
  const { title, confirmLabel, isBusy, error, onConfirm, onCancel, children } = props
  const dialogRef = useRef<HTMLDialogElement>(null)
  const titleId = useId()

  // The browser opens a modal dialog through a method call, not an attribute. An
  // effect runs after React has put the element on the page, and its return value
  // undoes the work when the component goes away.
  useEffect(() => {
    const dialog = dialogRef.current
    dialog?.showModal()
    return () => dialog?.close()
  }, [])

  return (
    <dialog
      ref={dialogRef}
      aria-labelledby={titleId}
      // "cancel" is the Escape key. Ignore it while the action is running.
      onCancel={(event) => {
        if (isBusy) event.preventDefault()
      }}
      // Tell the parent if the browser closed the dialog. (In development React
      // runs effects twice, which reports a close for a dialog that is open.)
      onClose={() => {
        if (!dialogRef.current?.open) onCancel()
      }}
      className="m-auto w-full max-w-md rounded-lg bg-white p-6 text-zinc-800 shadow-xl backdrop:bg-black/50 dark:bg-zinc-900 dark:text-zinc-200"
    >
      <h2 id={titleId} className="text-lg font-semibold text-zinc-950 dark:text-white">
        {title}
      </h2>
      <div className="mt-2">{children}</div>
      {error && (
        <div className="mt-4">
          <SaveError title="That did not work" error={error} />
        </div>
      )}
      <div className="mt-6 flex justify-end gap-2">
        {/* Cancel comes first, so it has the focus when the dialog opens. */}
        <button type="button" onClick={onCancel} disabled={isBusy} className={buttonStyles.secondary}>
          Cancel
        </button>
        <button type="button" onClick={onConfirm} disabled={isBusy} className={buttonStyles.danger}>
          {confirmLabel}
        </button>
      </div>
    </dialog>
  )
}
