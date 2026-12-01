import { Link } from 'react-router'
import { PageHeading } from '../components/PageHeading'

export function NotFoundPage() {
  return (
    <>
      <PageHeading>Page not found</PageHeading>
      <p>
        There is nothing at this address.{' '}
        {/* Link changes page without reloading the app; <a href> would reload it. */}
        <Link to="/" className="text-violet-700 underline dark:text-violet-400">
          Go to your playthroughs
        </Link>
        .
      </p>
    </>
  )
}
