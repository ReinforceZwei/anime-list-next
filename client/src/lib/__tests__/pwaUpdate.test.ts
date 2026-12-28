import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  APPLY_PENDING_UPDATE_KEY,
  UPDATE_CHECK_MS,
  applyPendingServiceWorkerUpdate,
  shouldCheckForUpdate,
} from '@/lib/pwaUpdate'

describe('shouldCheckForUpdate', () => {
  const now = 1_800_000_000_000

  it('allows a check when none has been recorded', () => {
    expect(shouldCheckForUpdate(now, 0)).toBe(true)
  })

  it('skips a check within one day of the last check', () => {
    expect(shouldCheckForUpdate(now, now - UPDATE_CHECK_MS + 1)).toBe(false)
  })

  it('allows a check once a full day has passed', () => {
    expect(shouldCheckForUpdate(now, now - UPDATE_CHECK_MS)).toBe(true)
  })
})

describe('applyPendingServiceWorkerUpdate', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    sessionStorage.clear()
  })

  it('does nothing when no worker is waiting', async () => {
    vi.stubGlobal('navigator', {
      serviceWorker: {
        getRegistration: async () => ({ waiting: null }),
      },
    })

    await expect(applyPendingServiceWorkerUpdate()).resolves.toBe(false)
    expect(sessionStorage.getItem(APPLY_PENDING_UPDATE_KEY)).toBeNull()
  })

  it('activates a waiting worker and reloads before the UI starts', async () => {
    const waiting = {
      state: 'installed',
      postMessage: vi.fn(),
      addEventListener: vi.fn((event: string, listener: () => void) => {
        if (event === 'statechange') {
          waiting.state = 'activated'
          listener()
        }
      }),
    }
    const reload = vi.fn()

    vi.stubGlobal('navigator', {
      serviceWorker: {
        getRegistration: async () => ({ waiting }),
      },
    })
    vi.stubGlobal('location', { reload })
    vi.stubGlobal('sessionStorage', sessionStorage)

    await expect(applyPendingServiceWorkerUpdate()).resolves.toBe(true)
    expect(waiting.postMessage).toHaveBeenCalledWith({ type: 'SKIP_WAITING' })
    expect(reload).toHaveBeenCalledOnce()
    expect(sessionStorage.getItem(APPLY_PENDING_UPDATE_KEY)).toBe('1')
  })

  it('does not reload in a loop if activation did not clear the waiting worker', async () => {
    sessionStorage.setItem(APPLY_PENDING_UPDATE_KEY, '1')
    const waiting = {
      state: 'installed',
      postMessage: vi.fn(),
      addEventListener: vi.fn(),
    }
    const reload = vi.fn()

    vi.stubGlobal('navigator', {
      serviceWorker: {
        getRegistration: async () => ({ waiting }),
      },
    })
    vi.stubGlobal('location', { reload })

    await expect(applyPendingServiceWorkerUpdate()).resolves.toBe(false)
    expect(waiting.postMessage).not.toHaveBeenCalled()
    expect(reload).not.toHaveBeenCalled()
  })
})
