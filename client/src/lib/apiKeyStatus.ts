import dayjs from 'dayjs'

/** PocketBase empty dates are blank or the zero datetime. */
export function hasApiKeyExpiry(expiresAt: string | undefined | null): boolean {
  if (!expiresAt) return false
  if (expiresAt.startsWith('0001-01-01')) return false
  return dayjs(expiresAt).isValid()
}

export function isApiKeyExpired(
  expiresAt: string | undefined | null,
  now: Date = new Date(),
): boolean {
  if (!hasApiKeyExpiry(expiresAt)) return false
  return dayjs(expiresAt).isBefore(now)
}

/** Convert a DateTimePicker value to the ISO string the plugin accepts. */
export function toApiKeyExpiryValue(
  value: Date | string | null,
): string | undefined {
  if (!value) return undefined
  const parsed = dayjs(value)
  if (!parsed.isValid()) return undefined
  return parsed.toISOString()
}
