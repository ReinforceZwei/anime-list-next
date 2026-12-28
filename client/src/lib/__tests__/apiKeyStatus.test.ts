import { describe, expect, it } from 'vitest'
import {
  hasApiKeyExpiry,
  isApiKeyExpired,
  toApiKeyExpiryValue,
} from '@/lib/apiKeyStatus'

describe('hasApiKeyExpiry', () => {
  it('treats blank and zero dates as no expiry', () => {
    expect(hasApiKeyExpiry('')).toBe(false)
    expect(hasApiKeyExpiry(null)).toBe(false)
    expect(hasApiKeyExpiry('0001-01-01 00:00:00.000Z')).toBe(false)
  })

  it('accepts PocketBase and ISO timestamps', () => {
    expect(hasApiKeyExpiry('2027-01-01 00:00:00.000Z')).toBe(true)
    expect(hasApiKeyExpiry('2027-01-01T00:00:00Z')).toBe(true)
  })
})

describe('isApiKeyExpired', () => {
  const now = new Date('2026-12-28T00:00:00Z')

  it('is false when there is no expiry', () => {
    expect(isApiKeyExpired('', now)).toBe(false)
  })

  it('compares against the given clock', () => {
    expect(isApiKeyExpired('2026-12-27T00:00:00Z', now)).toBe(true)
    expect(isApiKeyExpired('2026-12-29T00:00:00Z', now)).toBe(false)
  })
})

describe('toApiKeyExpiryValue', () => {
  it('returns undefined for empty picker values', () => {
    expect(toApiKeyExpiryValue(null)).toBeUndefined()
  })

  it('serializes a date as ISO 8601', () => {
    expect(toApiKeyExpiryValue(new Date('2027-06-01T12:30:00.000Z'))).toBe(
      '2027-06-01T12:30:00.000Z',
    )
  })
})
