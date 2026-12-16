import { ClientResponseError } from 'pocketbase'
import { pb } from '@/lib/pb'
import type { SeasonMatchInput } from '@/types/season'

export interface RefreshResult {
  status: 'started' | 'running' | 'cooldown'
  retryAfterSeconds?: number
}

export async function refreshSeason(key: string): Promise<RefreshResult> {
  try {
    return await pb.send<RefreshResult>(`/api/seasons/${key}/refresh`, {
      method: 'POST',
    })
  } catch (err) {
    if (err instanceof ClientResponseError && (err.status === 409 || err.status === 429)) {
      const data = err.data as { retryAfterSeconds?: number } | undefined
      return {
        status: err.status === 409 ? 'running' : 'cooldown',
        retryAfterSeconds: data?.retryAfterSeconds,
      }
    }
    throw err
  }
}

export function setSeasonMatch(id: string, body: SeasonMatchInput) {
  return pb.send(`/api/seasons/entries/${id}/match`, { method: 'POST', body })
}
