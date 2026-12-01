// Which year tabs a playthrough appears under (docs/SPEC.md section 2). These are
// plain functions: the current year is passed in, which makes them easy to test.
import type { Playthrough } from '../api/types'

/** One tab: a year, or the playthroughs with no dates. */
export type YearTab = number | 'none'

type Dated = Pick<Playthrough, 'status' | 'started_on' | 'completed_on'>

// Reads the year straight from the text. new Date("2026-01-01") means midnight
// UTC, which is still 2025 in time zones west of London.
function yearOf(date: string): number {
  return Number(date.slice(0, 4))
}

/** Every year a playthrough was played in, oldest first. Empty if it has no dates. */
export function yearsOf(playthrough: Dated, currentYear: number): number[] {
  const { status, started_on, completed_on } = playthrough
  const start = started_on ?? completed_on
  if (start === null) return []

  const first = yearOf(start)
  let last = first
  if (completed_on !== null) {
    last = yearOf(completed_on)
  } else if (status === 'playing') {
    // Still going, so it runs to now. (A start date in the future stays put.)
    last = Math.max(first, currentYear)
  }
  return Array.from({ length: last - first + 1 }, (_, index) => first + index)
}

export function isInTab(playthrough: Dated, tab: YearTab, currentYear: number): boolean {
  const years = yearsOf(playthrough, currentYear)
  return tab === 'none' ? years.length === 0 : years.includes(tab)
}

/** The most recent tab a playthrough is under: where to show it after saving. */
export function latestTab(playthrough: Dated, currentYear: number): YearTab {
  return yearsOf(playthrough, currentYear).at(-1) ?? 'none'
}

/** The address to show a playthrough under: its latest year's tab. */
export function homePath(playthrough: Dated, currentYear: number): string {
  return tabPath(latestTab(playthrough, currentYear), currentYear)
}

/**
 * The tabs to offer, newest year first and "none" last. The current year and the
 * selected tab are always there, even when empty.
 */
export function yearTabs(playthroughs: Dated[], selected: YearTab, currentYear: number): YearTab[] {
  const all: YearTab[] = [
    currentYear,
    selected,
    ...playthroughs.flatMap((playthrough) => yearsOf(playthrough, currentYear)),
  ]
  // A Set keeps one of each.
  const years = [...new Set(all.filter((tab) => tab !== 'none'))].sort((a, b) => b - a)

  const hasUndated = playthroughs.some((p) => isInTab(p, 'none', currentYear))
  return hasUndated || selected === 'none' ? [...years, 'none'] : years
}

/** Reads the ?year= part of the address. Anything unusable means the current year. */
export function parseTab(text: string | null, currentYear: number): YearTab {
  if (text === 'none') return 'none'
  return text !== null && /^\d{4}$/.test(text) ? Number(text) : currentYear
}

/** The address of a tab. The current year is the plain home page. */
export function tabPath(tab: YearTab, currentYear: number): string {
  return tab === currentYear ? '/' : `/?year=${tab}`
}
