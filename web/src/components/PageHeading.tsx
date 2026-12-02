import type { ReactNode } from 'react'

export function PageHeading({ children }: { children: ReactNode }) {
  return <h1 className="mb-4 text-2xl font-semibold text-zinc-950 dark:text-white">{children}</h1>
}
