/** One bar: its label, its size, and the same thing in words. */
export interface Bar {
  label: string
  value: number
  /** The part of value that is an estimate, drawn in a lighter shade. */
  estimated?: number
  text: string
}

export const recordedShade = 'bg-violet-700 dark:bg-violet-400'
export const estimatedShade = 'bg-violet-400 dark:bg-violet-700'

/**
 * A horizontal bar chart. It is a real table, so the numbers can be read without
 * seeing the bars, by screen readers too.
 */
export function BarTable({ caption, bars }: { caption: string; bars: Bar[] }) {
  const largest = Math.max(...bars.map((bar) => bar.value))

  return (
    <table className="w-full text-left text-sm">
      <caption className="sr-only">{caption}</caption>
      <tbody>
        {bars.map(({ label, value, estimated = 0, text }) => (
          // title shows a tooltip when the pointer rests anywhere on the row.
          <tr key={label} title={`${label}: ${text}`} className="hover:bg-zinc-100 dark:hover:bg-zinc-900">
            <th scope="row" className="py-1.5 pr-3 font-normal sm:w-px sm:whitespace-nowrap">
              {label}
            </th>
            <td className="w-2/5 py-1.5 sm:w-full" aria-hidden="true">
              {/* The bar's width is its share of the longest one. It is worked
                  out while the page runs, so it goes in "style": Tailwind only
                  knows classes written in the code. Inside it, flexGrow shares
                  the width between the two shades, with a gap to part them. */}
              <div
                className="flex h-4 gap-0.5 overflow-hidden rounded-r"
                style={{ width: `${(value / largest) * 100}%` }}
              >
                {value > estimated && (
                  <div className={recordedShade} style={{ flexGrow: value - estimated }} />
                )}
                {estimated > 0 && (
                  <div className={estimatedShade} style={{ flexGrow: estimated }} />
                )}
              </div>
            </td>
            <td className="py-1.5 pl-3 text-zinc-950 sm:whitespace-nowrap dark:text-white">{text}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
