import { describe, expect, it } from 'vitest'
import { checkLogIn, checkSignUp } from './credentials'

describe('checkSignUp', () => {
  it('accepts a good username and password', () => {
    expect(checkSignUp('bea_1', 'long enough')).toEqual({})
    expect(checkSignUp('  Adrian  ', 'x'.repeat(72))).toEqual({}) // spaces around a name are trimmed
  })

  it('checks the username', () => {
    expect(checkSignUp('ab', 'long enough').username).toMatch('3 to 30')
    expect(checkSignUp('a'.repeat(31), 'long enough').username).toMatch('3 to 30')
    expect(checkSignUp('has space', 'long enough').username).toMatch('letters, digits')
    expect(checkSignUp('émile', 'long enough').username).toMatch('letters, digits')
  })

  it('checks the password length in bytes, as the API does', () => {
    expect(checkSignUp('bea_1', 'short').password).toMatch('at least 8')
    expect(checkSignUp('bea_1', 'x'.repeat(73)).password).toMatch('at most 72')
    // 37 two-byte characters are 74 bytes but only 37 characters.
    expect(checkSignUp('bea_1', 'é'.repeat(37)).password).toMatch('at most 72')
  })
})

describe('checkLogIn', () => {
  it('only needs both filled in', () => {
    expect(checkLogIn('a', 'b')).toEqual({})
    expect(Object.keys(checkLogIn('  ', ''))).toEqual(['username', 'password'])
  })
})
