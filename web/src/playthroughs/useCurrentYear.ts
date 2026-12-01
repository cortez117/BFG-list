import { useState } from 'react'

/**
 * This year, read from the clock once when a component first appears. Rendering
 * should give the same result for the same props and state, and the clock is
 * neither. A function passed to useState runs only the first time.
 */
export function useCurrentYear(): number {
  const [year] = useState(() => new Date().getFullYear())
  return year
}
