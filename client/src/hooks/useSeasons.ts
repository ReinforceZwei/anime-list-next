import { useEffect, useRef } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ClientResponseError } from 'pocketbase'
import { pb, Collections } from '@/lib/pb'
import type { SeasonEntry, SeasonRecord, SeasonRun } from '@/types/season'

export const seasonQueryKey = ['seasons'] as const

export function useSeasonList() {
  return useQuery({
    queryKey: [...seasonQueryKey, 'list'],
    queryFn: () =>
      pb.collection<SeasonRecord>(Collections.Seasons).getFullList({ sort: '-key' }),
  })
}

export function useSeason(key: string) {
  return useQuery({
    queryKey: [...seasonQueryKey, 'one', key],
    enabled: key.length === 6,
    retry: (count, err) =>
      !(err instanceof ClientResponseError && err.status === 404) && count < 2,
    queryFn: () =>
      pb.collection<SeasonRecord>(Collections.Seasons).getFirstListItem(`key="${key}"`),
  })
}

export function useSeasonEntries(seasonId: string | undefined) {
  return useQuery({
    queryKey: [...seasonQueryKey, 'entries', seasonId],
    enabled: Boolean(seasonId),
    queryFn: () =>
      pb.collection<SeasonEntry>(Collections.SeasonEntries).getFullList({
        filter: `season="${seasonId}"`,
        sort: 'order',
      }),
  })
}

export function useSeasonRuns(key: string) {
  return useQuery({
    queryKey: [...seasonQueryKey, 'runs', key],
    enabled: key.length === 6,
    queryFn: () =>
      pb.collection<SeasonRun>(Collections.SeasonRuns).getList(1, 8, {
        filter: `seasonKey="${key}"`,
        sort: '-startedAt',
      }),
  })
}

// useRefreshCompletion polls until a sync writes a run newer than baselineId.
export function useRefreshCompletion(
  key: string,
  active: boolean,
  baselineId: string | null,
  onDone: (run: SeasonRun) => void,
) {
  const onDoneRef = useRef(onDone)
  useEffect(() => {
    onDoneRef.current = onDone
  }, [onDone])
  useEffect(() => {
    if (!active || key.length !== 6) return
    let cancelled = false
    let finished = false
    const timer = setInterval(() => {
      pb.collection<SeasonRun>(Collections.SeasonRuns)
        .getList(1, 1, {
          filter: `seasonKey="${key}"`,
          sort: '-startedAt',
        })
        .then((page) => {
          const newest = page.items[0]
          if (finished || cancelled || !newest || newest.id === baselineId) return
          finished = true
          onDoneRef.current(newest)
        })
        .catch(() => {})
    }, 3000)
    return () => {
      cancelled = true
      clearInterval(timer)
    }
  }, [active, baselineId, key])
}

// useSeasonLive refreshes the season queries when the server writes rows.
// Sync creates many entries at once, so the invalidation is debounced.
export function useSeasonLive() {
  const queryClient = useQueryClient()
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined
    const schedule = () => {
      if (timer) clearTimeout(timer)
      timer = setTimeout(() => {
        queryClient.invalidateQueries({ queryKey: [...seasonQueryKey] })
      }, 500)
    }
    const subs = [
      pb.collection(Collections.Seasons).subscribe('*', schedule),
      pb.collection(Collections.SeasonEntries).subscribe('*', schedule),
      pb.collection(Collections.SeasonRuns).subscribe('*', schedule),
    ]
    return () => {
      if (timer) clearTimeout(timer)
      for (const sub of subs) sub.then((unsub) => unsub()).catch(() => {})
    }
  }, [queryClient])
}
