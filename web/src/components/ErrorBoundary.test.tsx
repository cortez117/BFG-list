import { screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { jsonResponse, renderApp, stubFetch } from '../test/utils'

describe('ErrorBoundary', () => {
  it('keeps the header working when a page crashes', async () => {
    // React reports the crash on the console, which is expected here.
    vi.spyOn(console, 'error').mockImplementation(() => {})
    // An object where the page expects a list makes it crash while rendering.
    stubFetch().mockImplementation(async (input) =>
      jsonResponse(String(input) === '/api/games' ? { not: 'a list' } : []),
    )
    const { user } = renderApp('/games')

    expect(await screen.findByRole('alert')).toHaveTextContent('Something went wrong on this page')

    await user.click(screen.getByRole('link', { name: 'Playthroughs' }))

    expect(screen.getByRole('heading', { name: 'Playthroughs' })).toBeInTheDocument()
    expect(screen.queryByText('Something went wrong on this page')).not.toBeInTheDocument()
  })
})
