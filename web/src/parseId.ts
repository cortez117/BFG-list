/** Reads an id from part of an address: a positive whole number, or null. */
export function parseId(text: string | undefined): number | null {
  return text && /^[1-9]\d*$/.test(text) ? Number(text) : null
}
