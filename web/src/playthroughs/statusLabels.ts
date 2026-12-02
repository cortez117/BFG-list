import type { Status } from '../api/types'

// Record<Status, string> makes the compiler insist on a label for every status.
export const statusLabels: Record<Status, string> = {
  backlog: 'Backlog',
  playing: 'Playing',
  completed: 'Completed',
  dropped: 'Dropped',
}
