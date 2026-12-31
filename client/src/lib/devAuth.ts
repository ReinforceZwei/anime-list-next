import { pb } from '@/lib/pb'
import { isUsableToken } from '@/lib/authSession'

export const DEFAULT_DEV_EMAIL = 'dev@example.com'
export const DEFAULT_DEV_PASSWORD = 'devdevdev'

export function isLocalPbUrl(url: string | undefined): boolean {
  if (!url) return false
  try {
    const { hostname } = new URL(url)
    return (
      hostname === 'localhost' ||
      hostname === '127.0.0.1' ||
      hostname === '::1' ||
      hostname === '[::1]'
    )
  } catch {
    return false
  }
}

export function shouldDevAutoLogin(
  env: {
    DEV: boolean
    VITE_DEV_AUTOLOGIN?: string
    VITE_PB_URL?: string
  } = import.meta.env,
): boolean {
  if (!env.DEV) return false
  if (env.VITE_DEV_AUTOLOGIN === 'false') return false
  return isLocalPbUrl(env.VITE_PB_URL)
}

/** Sign in as the local seed user when Vite is talking to a local PocketBase. */
export async function maybeDevAutoLogin(): Promise<void> {
  if (!shouldDevAutoLogin()) return
  if (isUsableToken(Date.now(), pb.authStore.token)) return

  const email = import.meta.env.VITE_DEV_EMAIL || DEFAULT_DEV_EMAIL
  const password = import.meta.env.VITE_DEV_PASSWORD || DEFAULT_DEV_PASSWORD

  try {
    await pb.collection('users').authWithPassword(email, password)
  } catch (err) {
    console.warn('[dev] auto-login failed; use the login page or check the seed user.', err)
  }
}
