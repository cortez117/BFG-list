// Runs before every test file.
import '@testing-library/jest-dom/vitest' // adds checks such as toBeInTheDocument
import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

// Remove what a test rendered, so the next one starts with an empty page.
afterEach(cleanup)
