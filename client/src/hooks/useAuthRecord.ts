import { useEffect, useState } from 'react'
import { pb } from '@/lib/pb'
import type { UserRecord } from '@/types/anime'

export function useAuthRecord() {
  const [record, setRecord] = useState(
    () => pb.authStore.record as UserRecord | null,
  )

  useEffect(
    () =>
      pb.authStore.onChange(() => {
        setRecord(pb.authStore.record as UserRecord | null)
      }),
    [],
  )

  return record
}
