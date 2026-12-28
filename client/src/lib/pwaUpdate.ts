import { createContext, useContext } from 'react'

export const UPDATE_CHECK_MS = 24 * 60 * 60 * 1000
export const LAST_UPDATE_CHECK_KEY = 'pwa-last-update-check'
export const APPLY_PENDING_UPDATE_KEY = 'pwa-apply-pending-update'
const SKIP_WAITING_MESSAGE = { type: 'SKIP_WAITING' }
const ACTIVATE_TIMEOUT_MS = 3000

export type PwaUpdateContextValue = {
  needRefresh: boolean
  updateApp: () => void
}

export function shouldCheckForUpdate(
  now = Date.now(),
  lastCheckMs = Number(localStorage.getItem(LAST_UPDATE_CHECK_KEY) || 0),
) {
  return now - lastCheckMs >= UPDATE_CHECK_MS
}

export function markUpdateChecked(now = Date.now()) {
  localStorage.setItem(LAST_UPDATE_CHECK_KEY, String(now))
}

function waitForWorkerActivation(worker: ServiceWorker) {
  if (worker.state === 'activated' || worker.state === 'redundant') {
    return Promise.resolve()
  }

  return new Promise<void>((resolve) => {
    const timeoutId = globalThis.setTimeout(resolve, ACTIVATE_TIMEOUT_MS)
    worker.addEventListener('statechange', () => {
      if (worker.state === 'activated' || worker.state === 'redundant') {
        globalThis.clearTimeout(timeoutId)
        resolve()
      }
    })
  })
}

/**
 * If a new worker is already waiting when the page loads, activate it and
 * reload before the UI renders. Manual refresh then lands on the new version
 * instead of showing the in-session update prompt.
 *
 * @returns true when a reload was started and the caller should not render.
 */
export async function applyPendingServiceWorkerUpdate() {
  if (!('serviceWorker' in navigator)) return false

  const registration = await navigator.serviceWorker.getRegistration()
  const waiting = registration?.waiting
  if (!waiting) {
    sessionStorage.removeItem(APPLY_PENDING_UPDATE_KEY)
    return false
  }

  if (sessionStorage.getItem(APPLY_PENDING_UPDATE_KEY) === '1') {
    sessionStorage.removeItem(APPLY_PENDING_UPDATE_KEY)
    return false
  }

  sessionStorage.setItem(APPLY_PENDING_UPDATE_KEY, '1')
  waiting.postMessage(SKIP_WAITING_MESSAGE)
  await waitForWorkerActivation(waiting)
  globalThis.location.reload()
  return true
}

export const PwaUpdateContext = createContext<PwaUpdateContextValue>({
  needRefresh: false,
  updateApp: () => {},
})

export function usePwaUpdate() {
  return useContext(PwaUpdateContext)
}
