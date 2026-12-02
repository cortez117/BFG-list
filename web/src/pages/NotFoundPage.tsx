import { Link } from 'react-router'
import { PageHeading } from '../components/PageHeading'
import { linkStyle } from '../components/styles'

export function NotFoundPage() {
  return (
    <>
      <PageHeading>Page not found</PageHeading>
      <p>
        There is nothing at this address.{' '}
        {/* Link changes page without reloading the app; <a href> would reload it. */}
        <Link to="/" className={linkStyle}>
          Go to your playthroughs
        </Link>
        .
      </p>
    </>
  )
}
