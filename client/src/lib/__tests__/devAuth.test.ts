import { describe, expect, it } from 'vitest'
import { isLocalPbUrl, shouldDevAutoLogin } from '@/lib/devAuth'

describe('isLocalPbUrl', () => {
  it('accepts localhost PocketBase URLs', () => {
    expect(isLocalPbUrl('http://127.0.0.1:8090/')).toBe(true)
    expect(isLocalPbUrl('http://localhost:8090')).toBe(true)
    expect(isLocalPbUrl('http://[::1]:8090/')).toBe(true)
  })

  it('rejects remote or invalid URLs', () => {
    expect(isLocalPbUrl('https://anime.example.com')).toBe(false)
    expect(isLocalPbUrl('')).toBe(false)
    expect(isLocalPbUrl(undefined)).toBe(false)
  })
})

describe('shouldDevAutoLogin', () => {
  it('enables auto-login for Vite against a local PocketBase', () => {
    expect(
      shouldDevAutoLogin({
        DEV: true,
        VITE_PB_URL: 'http://127.0.0.1:8090/',
      }),
    ).toBe(true)
  })

  it('can be turned off and never runs outside Vite dev', () => {
    expect(
      shouldDevAutoLogin({
        DEV: true,
        VITE_DEV_AUTOLOGIN: 'false',
        VITE_PB_URL: 'http://127.0.0.1:8090/',
      }),
    ).toBe(false)
    expect(
      shouldDevAutoLogin({
        DEV: false,
        VITE_PB_URL: 'http://127.0.0.1:8090/',
      }),
    ).toBe(false)
  })
})
