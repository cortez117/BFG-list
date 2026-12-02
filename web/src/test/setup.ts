// Runs before every test file.
import '@testing-library/jest-dom/vitest' // adds checks such as toBeInTheDocument
import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

// Remove what a test rendered, so the next one starts with an empty page.
afterEach(cleanup)

// jsdom cannot open dialogs yet, so stand in for the two methods the app calls.
HTMLDialogElement.prototype.showModal = function () {
  this.open = true
}
HTMLDialogElement.prototype.close = function () {
  if (!this.open) return
  this.open = false
  this.dispatchEvent(new Event('close'))
}
