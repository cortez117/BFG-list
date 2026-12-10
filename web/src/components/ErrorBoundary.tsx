import { Component, type ReactNode } from 'react'
import { buttonStyles, errorBox } from './styles'

interface State {
  error: Error | null
}

/**
 * Catches a crash while the components inside it are rendering, and shows a
 * message in their place. Without one, React removes the whole page.
 *
 * It has to be a class: React has no hook for this. It does not see errors from
 * event handlers or failed requests; those are handled where they happen.
 */
export class ErrorBoundary extends Component<{ children: ReactNode }, State> {
  state: State = { error: null }

  // React calls this with what was thrown, and uses the result as the new state.
  static getDerivedStateFromError(error: Error): State {
    return { error }
  }

  render() {
    if (!this.state.error) return this.props.children

    return (
      <div role="alert" className={errorBox}>
        <p className="font-semibold">Something went wrong on this page</p>
        <p>Your saved data is not affected.</p>
        <button
          type="button"
          onClick={() => this.setState({ error: null })}
          className={`${buttonStyles.danger} mt-3`}
        >
          Try again
        </button>
      </div>
    )
  }
}
