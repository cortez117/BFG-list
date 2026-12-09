/**
 * A game's cover art, or an empty box of the same size. The picture is only
 * decoration, as the name is always written beside it, hence the empty alt text.
 */
export function Cover({ url, className = 'h-16 w-12' }: { url: string | null; className?: string }) {
  const box = `${className} shrink-0 rounded bg-zinc-200 object-cover dark:bg-zinc-800`
  return url ? <img src={url} alt="" loading="lazy" className={box} /> : <div className={box} />
}
