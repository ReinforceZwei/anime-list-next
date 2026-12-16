import type { RecordModel } from 'pocketbase'

export interface SeasonLink {
  label: string
  url: string
}

export interface SeasonRecord extends RecordModel {
  key: string
  label: string
  source: string
  sourceUrl: string
  declaredCount: number
  categoryCounts: Record<string, number> | null
  mainCount: number
  footerCount: number
  contentHash: string
  lastCheckedAt: string
  lastChangedAt: string
  status: '' | 'ok' | 'failed' | 'not_published'
  failureCount: number
  lastError: string
  needsReviewCount: number
}

export interface SeasonEntry extends RecordModel {
  season: string
  entryKey: string
  marker: string
  order: number
  group: '' | 'main' | 'footer'
  category: string
  tags: string
  footerKind: string
  titleCn: string
  titleJp: string
  broadcast: string
  broadcastExtra: string
  staff: string
  cast: string
  links: SeasonLink[] | null
  cover: string
  coverSourceUrl: string
  bgmId: number
  bgmNameCn: string
  synopsis: string
  enrichmentStatus: string
  tmdbMediaType: '' | 'tv' | 'movie'
  tmdbId: number
  tmdbSeasonNumber: number
  matchStatus: string
  matchOrigin: string
  confidence: number
  state: '' | 'active' | 'missing'
  missingSince: string
  changeKind: '' | 'new' | 'changed' | 'missing'
}

export interface SeasonRun extends RecordModel {
  seasonKey: string
  trigger: '' | 'cron' | 'manual'
  outcome: '' | 'updated' | 'unchanged' | 'not_published' | 'failed'
  startedAt: string
  finishedAt: string
  httpStatus: number
  error: string
}

export interface SeasonMatchInput {
  tmdbMediaType: 'tv' | 'movie'
  tmdbId: number
  tmdbSeasonNumber: number
  matchStatus: 'manual' | 'confirmed' | 'rejected'
}

export function isConfidentMatch(entry: SeasonEntry) {
  if (entry.tmdbId <= 0) return false
  if (entry.tmdbMediaType !== 'tv' && entry.tmdbMediaType !== 'movie') return false
  return (
    entry.matchStatus === 'auto' ||
    entry.matchStatus === 'confirmed' ||
    entry.matchStatus === 'manual'
  )
}
