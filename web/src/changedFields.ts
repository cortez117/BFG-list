/**
 * The fields that differ between two versions, which is all an update should send.
 * It is generic: T is whatever kind of object the caller passes in.
 */
export function changedFields<T extends object>(before: T, after: T): Partial<T> {
  const changed = Object.entries(after).filter(
    // Comparing as JSON also handles lists, such as genre ids.
    ([key, value]) => JSON.stringify(value) !== JSON.stringify(before[key as keyof T]),
  )
  return Object.fromEntries(changed) as Partial<T>
}
