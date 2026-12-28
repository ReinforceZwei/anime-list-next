import { useEffect, useMemo, useRef, type ReactNode } from 'react'
import { notifications } from '@mantine/notifications'
import { useRegisterSW } from 'virtual:pwa-register/react'
import {
  PwaUpdateContext,
  UPDATE_CHECK_MS,
  markUpdateChecked,
  shouldCheckForUpdate,
} from '@/lib/pwaUpdate'

const UPDATE_NOTIFICATION_ID = 'pwa-update'

export function PwaUpdateProvider({ children }: { children: ReactNode }) {
  const {
    needRefresh: [needRefresh],
    updateServiceWorker,
  } = useRegisterSW({ immediate: true })

  const updateApp = useMemo(
    () => () => {
      void updateServiceWorker(true)
    },
    [updateServiceWorker],
  )

  const notifiedRef = useRef(false)

  useEffect(() => {
    if (!needRefresh || notifiedRef.current) return
    notifiedRef.current = true
    notifications.show({
      id: UPDATE_NOTIFICATION_ID,
      title: '有新版本',
      message: '點擊以更新，或稍後從選單更新',
      color: 'grape',
      autoClose: 4000,
      onClick: updateApp,
    })
  }, [needRefresh, updateApp])

  useEffect(() => {
    if (!('serviceWorker' in navigator)) return

    let cancelled = false
    let intervalId = 0
    let registration: ServiceWorkerRegistration | undefined

    const checkForUpdate = () => {
      if (!registration || registration.installing || !navigator.onLine) return
      if (!shouldCheckForUpdate()) return
      markUpdateChecked()
      void registration.update()
    }

    const onVisible = () => {
      if (document.visibilityState === 'visible') checkForUpdate()
    }

    void navigator.serviceWorker.ready.then((readyRegistration) => {
      if (cancelled) return
      registration = readyRegistration
      // Page load already triggers the browser/Workbox update check.
      markUpdateChecked()
      intervalId = window.setInterval(checkForUpdate, UPDATE_CHECK_MS)
      document.addEventListener('visibilitychange', onVisible)
    })

    return () => {
      cancelled = true
      window.clearInterval(intervalId)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [])

  const value = useMemo(
    () => ({ needRefresh, updateApp }),
    [needRefresh, updateApp],
  )

  return (
    <PwaUpdateContext.Provider value={value}>
      {children}
    </PwaUpdateContext.Provider>
  )
}
