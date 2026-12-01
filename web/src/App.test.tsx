import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { jsonResponse, renderApp, stubFetch } from './test/utils'

describe('navigation', () => {
  it('opens on the playthroughs page', () => {
    stubFetch().mockImplementation(async () => jsonResponse([]))
    renderApp('/')

    expect(screen.getByRole('heading', { name: 'Playthroughs' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Playthroughs' })).toHaveAttribute('aria-current', 'page')
  })

  it('moves between pages from the header', async () => {
    stubFetch().mockImplementation(async () => jsonResponse([]))
    const { user } = renderApp('/')

    await user.click(screen.getByRole('link', { name: 'Games' }))

    expect(screen.getByRole('heading', { name: 'Games' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Games' })).toHaveAttribute('aria-current', 'page')
    expect(screen.getByRole('link', { name: 'Playthroughs' })).not.toHaveAttribute('aria-current')
  })

  it('says when there is no such page', () => {
    renderApp('/nowhere')

    expect(screen.getByRole('heading', { name: 'Page not found' })).toBeInTheDocument()
  })
})
