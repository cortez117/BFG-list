import { Link } from 'react-router'
import { useSignUp } from '../api/session'
import { CredentialsForm } from '../auth/CredentialsForm'
import { PageHeading } from '../components/PageHeading'
import { linkStyle } from '../components/styles'

export function SignUpPage() {
  const signUp = useSignUp()

  return (
    <>
      <PageHeading>Sign up</PageHeading>
      <CredentialsForm
        mode="signup"
        submitLabel="Sign up"
        isSaving={signUp.isPending}
        saveError={signUp.error}
        onSubmit={(credentials) => signUp.mutate(credentials)}
      />
      <p className="mt-6">
        Already have an account?{' '}
        <Link to="/login" className={linkStyle}>
          Log in
        </Link>
      </p>
    </>
  )
}
