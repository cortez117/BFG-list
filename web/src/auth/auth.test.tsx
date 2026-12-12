import { QueryClient } from '@tanstack/react-query'
import { screen, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ApiError } from '../api/client'
import { meKey } from '../api/session'
import { createQueryClient } from '../queryClient'
import { apiError, fakeApi, jsonResponse, renderApp } from '../test/utils'

const tester = { id: 1, username: 'tester' }
const notLoggedIn = () => jsonResponse(apiError('unauthorized', 'you are not logged in'), 401)

describe('login gate', () => {
  it('sends someone who is not logged in to the login page', async () => {
    fakeApi({ 'GET /api/users/me': notLoggedIn })

    renderApp('/games', { loggedIn: false })

    expect(await screen.findByRole('heading', { name: 'Log in' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Games' })).not.toBeInTheDocument()
  })

  it('shows the pages to someone who is logged in', async () => {
    fakeApi({ 'GET /api/users/me': () => jsonResponse(tester), 'GET /api/games': () => jsonResponse([]) })

    renderApp('/games', { loggedIn: false })

    expect(await screen.findByRole('heading', { name: 'Games' })).toBeInTheDocument()
    expect(screen.getByText('tester')).toBeInTheDocument()
  })

  it('says so when the login could not be checked, and can try again', async () => {
    let up = false
    fakeApi({
      'GET /api/users/me': () =>
        up ? jsonResponse(tester) : jsonResponse(apiError('internal', 'something went wrong'), 500),
      'GET /api/games': () => jsonResponse([]),
    })
    const { user } = renderApp('/games', { loggedIn: false })

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not check your login')
    up = true
    await user.click(screen.getByRole('button', { name: 'Try again' }))

    expect(await screen.findByRole('heading', { name: 'Games' })).toBeInTheDocument()
  })

  it('shows the login and sign-up pages to someone who is not logged in', async () => {
    fakeApi({ 'GET /api/users/me': notLoggedIn })

    renderApp('/signup', { loggedIn: false })

    expect(await screen.findByRole('heading', { name: 'Sign up' })).toBeInTheDocument()
  })

  it('moves a logged-in person off the login page', async () => {
    fakeApi({ 'GET /api/playthroughs': () => jsonResponse([]) })

    renderApp('/login')

    expect(await screen.findByRole('heading', { name: 'Playthroughs' })).toBeInTheDocument()
  })
})

describe('logging in', () => {
  it('logs in and opens the home page, not the page that was asked for', async () => {
    const sent = fakeApi({
      'GET /api/users/me': notLoggedIn,
      'POST /api/session': () => jsonResponse(tester, 201),
      'GET /api/playthroughs': () => jsonResponse([]),
    })
    const { user } = renderApp('/games', { loggedIn: false }) // sent to the login page first

    await user.type(await screen.findByLabelText('Username'), '  tester ')
    await user.type(screen.getByLabelText('Password'), 'a password')
    await user.click(screen.getByRole('button', { name: 'Log in' }))

    expect(await screen.findByRole('heading', { name: 'Playthroughs' })).toBeInTheDocument()
    expect(sent.find((request) => request.method === 'POST')?.body).toEqual({
      username: 'tester', // trimmed
      password: 'a password',
    })
  })

  it('shows the answer when the password is wrong, and keeps the form', async () => {
    fakeApi({
      'GET /api/users/me': notLoggedIn,
      'POST /api/session': () =>
        jsonResponse(apiError('unauthorized', 'wrong username or password'), 401),
    })
    const { user } = renderApp('/login', { loggedIn: false })

    await user.type(await screen.findByLabelText('Username'), 'tester')
    await user.type(screen.getByLabelText('Password'), 'wrong')
    await user.click(screen.getByRole('button', { name: 'Log in' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('wrong username or password')
    expect(screen.getByLabelText('Username')).toHaveValue('tester')
  })

  it('does not send a form with nothing in it', async () => {
    const sent = fakeApi({ 'GET /api/users/me': notLoggedIn })
    const { user } = renderApp('/login', { loggedIn: false })

    await user.click(await screen.findByRole('button', { name: 'Log in' }))

    expect(screen.getByText('Enter your username.')).toBeInTheDocument()
    expect(screen.getByText('Enter your password.')).toBeInTheDocument()
    expect(sent.some((request) => request.method === 'POST')).toBe(false)
  })
})

describe('signing up', () => {
  it('checks the form first, then signs up and logs in', async () => {
    const sent = fakeApi({
      'GET /api/users/me': notLoggedIn,
      'POST /api/users': () => jsonResponse(tester, 201),
      'GET /api/playthroughs': () => jsonResponse([]),
    })
    const { user } = renderApp('/signup', { loggedIn: false })

    await user.type(await screen.findByLabelText('Username'), 'ab')
    await user.type(screen.getByLabelText('Password'), 'short')
    await user.click(screen.getByRole('button', { name: 'Sign up' }))
    expect(screen.getByText('Use 3 to 30 characters.')).toBeInTheDocument()
    expect(screen.getByText('Use at least 8 characters.')).toBeInTheDocument()
    expect(sent.some((request) => request.method === 'POST')).toBe(false)

    await user.type(screen.getByLabelText('Username'), 'c')
    await user.type(screen.getByLabelText('Password'), 'longer now')
    await user.click(screen.getByRole('button', { name: 'Sign up' }))

    expect(await screen.findByRole('heading', { name: 'Playthroughs' })).toBeInTheDocument()
    expect(sent.find((request) => request.method === 'POST')?.body).toEqual({
      username: 'abc',
      password: 'shortlonger now',
    })
  })

  it('says when the username is taken', async () => {
    fakeApi({
      'GET /api/users/me': notLoggedIn,
      'POST /api/users': () => jsonResponse(apiError('conflict', 'that username is taken'), 409),
    })
    const { user } = renderApp('/signup', { loggedIn: false })

    await user.type(await screen.findByLabelText('Username'), 'tester')
    await user.type(screen.getByLabelText('Password'), 'long enough')
    await user.click(screen.getByRole('button', { name: 'Sign up' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('that username is taken')
  })
})

describe('logging out', () => {
  it('logs out, returns to the login page, and forgets the data', async () => {
    const sent = fakeApi({
      'GET /api/playthroughs': () => jsonResponse([]),
      'DELETE /api/session': () => new Response(null, { status: 204 }),
    })
    const { user } = renderApp('/')
    await screen.findByRole('heading', { name: 'Playthroughs' })

    await user.click(screen.getByRole('button', { name: 'Log out' }))

    expect(await screen.findByRole('heading', { name: 'Log in' })).toBeInTheDocument()
    expect(sent.some((request) => request.method === 'DELETE' && request.path === '/api/session')).toBe(true)
  })
})

describe('an ended session', () => {
  it('sends the person to the login page when the API says 401', async () => {
    const queryClient = createQueryClient()
    queryClient.setQueryData(meKey, tester)
    queryClient.setQueryData(['games'], [])

    await queryClient
      .fetchQuery({
        queryKey: ['playthroughs'],
        queryFn: () => Promise.reject(new ApiError(401, 'unauthorized', 'you are not logged in')),
        retry: false,
      })
      .catch(() => undefined)

    await waitFor(() => expect(queryClient.getQueryData(meKey)).toBeNull())
    expect(queryClient.getQueryData(['games'])).toBeUndefined() // the old user's data is gone
  })

  it('does not treat a 401 about the login itself as an ended session', async () => {
    const queryClient: QueryClient = createQueryClient()
    queryClient.setQueryData(meKey, tester)

    await queryClient
      .fetchQuery({
        queryKey: meKey,
        queryFn: () => Promise.reject(new ApiError(401, 'unauthorized', 'you are not logged in')),
        retry: false,
      })
      .catch(() => undefined)

    expect(queryClient.getQueryData(meKey)).toEqual(tester)
  })
})
