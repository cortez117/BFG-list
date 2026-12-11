// Tailwind class lists used in more than one place.

const button =
  'inline-block cursor-pointer rounded-md px-3 py-1.5 text-sm font-medium disabled:cursor-default disabled:opacity-60'

export const buttonStyles = {
  primary: `${button} bg-violet-700 text-white hover:bg-violet-800`,
  secondary: `${button} border border-zinc-300 hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800`,
  danger: `${button} bg-red-700 text-white hover:bg-red-800`,
}

export const inputStyle =
  'mt-1 block w-full rounded-md border border-zinc-300 bg-white px-3 py-1.5 dark:border-zinc-700 dark:bg-zinc-900 aria-invalid:border-red-600 dark:aria-invalid:border-red-500'

export const errorBox =
  'rounded-lg border border-red-300 bg-red-50 p-4 text-red-900 dark:border-red-900 dark:bg-red-950 dark:text-red-200'

export const linkStyle = 'text-violet-700 underline dark:text-violet-400'
