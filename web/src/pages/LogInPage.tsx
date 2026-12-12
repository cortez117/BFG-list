import { Link } from 'react-router'
import { useLogIn } from '../api/session'
import { CredentialsForm } from '../auth/CredentialsForm'
import { PageHeading } from '../components/PageHeading'
import { linkStyle } from '../components/styles'

export function LogInPage() {
  const logIn = useLogIn()

  return (
    <>
      <PageHeading>Log in</PageHeading>
      <CredentialsForm
        mode="login"
        submitLabel="Log in"
        isSaving={logIn.isPending}
        saveError={logIn.error}
        onSubmit={(credentials) => logIn.mutate(credentials)}
      />
      <p className="mt-6">
        New here?{' '}
        <Link to="/signup" className={linkStyle}>
          Sign up
        </Link>
      </p>
    </>
  )
}
