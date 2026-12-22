import type { AnimeRecord } from '@/types/anime'
import type { SeasonAnimeItem, SeasonTmdbRef } from '@/types/season'

export type SeasonListState = 'present' | 'backfill' | 'absent'

export const WEEKDAY_LABELS = ['週日', '週一', '週二', '週三', '週四', '週五', '週六']

const SEASON_RANK: Record<string, number> = { 冬: 1, 春: 2, 夏: 3, 秋: 4 }

/** Latest broadcast season first: 2027秋, then 2027夏, …, then earlier years. */
export function sortSeasonLabels(labels: string[]): string[] {
  return [...labels].sort((a, b) => seasonSortKey(b) - seasonSortKey(a))
}

function seasonSortKey(label: string): number {
  const match = /^(\d{4})(春|夏|秋|冬)$/.exec(label)
  if (!match) return Number.NEGATIVE_INFINITY
  return Number(match[1]) * 10 + SEASON_RANK[match[2]]
}

const WEEKDAY_ORDER = [1, 2, 3, 4, 5, 6, 0]

export function seasonItemTitle(item: SeasonAnimeItem): string {
  return (
    item.title.chinese ||
    item.title.chineseTraditional ||
    item.title.primary ||
    item.title.english ||
    item.title.japanese ||
    String(item.bgmId)
  )
}

export function seasonSearchQuery(item: SeasonAnimeItem): string {
  return (
    item.title.chinese ||
    item.title.chineseTraditional ||
    item.title.primary ||
    item.title.japanese ||
    ''
  )
}

function sameTmdb(record: AnimeRecord, tmdb: SeasonTmdbRef): boolean {
  if (record.tmdbMediaType !== tmdb.tmdbMediaType || record.tmdbId !== tmdb.tmdbId) {
    return false
  }
  if (tmdb.tmdbMediaType === 'movie') return true
  return (record.tmdbSeasonNumber ?? 0) === (tmdb.tmdbSeasonNumber ?? 0)
}

/**
 * bangumiId wins. A TMDb-key hit on a record that has no bangumiId is a
 * backfill (update that record). A TMDb-key hit that already belongs to a
 * different Bangumi entry is not a duplicate.
 */
export function seasonListState(
  records: AnimeRecord[],
  item: { bgmId: number; tmdb: SeasonTmdbRef | null },
): SeasonListState {
  if (item.bgmId && records.some((record) => record.bangumiId === item.bgmId)) {
    return 'present'
  }
  if (!item.tmdb) return 'absent'
  const match = records.find((record) => sameTmdb(record, item.tmdb!))
  if (!match) return 'absent'
  if (!match.bangumiId) return 'backfill'
  if (match.bangumiId === item.bgmId) return 'present'
  return 'absent'
}

export interface SeasonGroup {
  key: string
  label: string
  items: SeasonAnimeItem[]
}

export function groupSeasonItems(
  items: SeasonAnimeItem[],
  groupBy: 'weekday' | 'none',
  sortBy: 'premiereDate' | 'rating' | 'title',
  sortOrder: 'asc' | 'desc',
): SeasonGroup[] {
  if (groupBy === 'none') {
    return [
      {
        key: 'all',
        label: '',
        items: sortSeasonItems(items, sortBy, sortOrder),
      },
    ]
  }

  const buckets = new Map<number | null, SeasonAnimeItem[]>()
  for (const item of items) {
    const key =
      item.weekday == null || item.weekday < 0 || item.weekday > 6
        ? null
        : item.weekday
    const list = buckets.get(key) ?? []
    list.push(item)
    buckets.set(key, list)
  }

  const groups: SeasonGroup[] = []
  for (const day of WEEKDAY_ORDER) {
    const list = buckets.get(day)
    if (!list?.length) continue
    groups.push({
      key: String(day),
      label: WEEKDAY_LABELS[day],
      items: sortSeasonItems(list, sortBy, sortOrder),
    })
  }
  const unscheduled = buckets.get(null)
  if (unscheduled?.length) {
    groups.push({
      key: 'unscheduled',
      label: '未排播',
      items: sortSeasonItems(unscheduled, sortBy, sortOrder),
    })
  }
  return groups
}

function sortSeasonItems(
  items: SeasonAnimeItem[],
  sortBy: 'premiereDate' | 'rating' | 'title',
  sortOrder: 'asc' | 'desc',
): SeasonAnimeItem[] {
  const direction = sortOrder === 'asc' ? 1 : -1
  return [...items].sort((a, b) => {
    if (sortBy === 'rating') {
      return ((a.rating ?? 0) - (b.rating ?? 0)) * direction
    }
    if (sortBy === 'title') {
      return (
        seasonItemTitle(a).localeCompare(seasonItemTitle(b), 'zh-Hant') *
        direction
      )
    }
    const ad = a.premiereDate ?? ''
    const bd = b.premiereDate ?? ''
    if (!ad && bd) return 1
    if (ad && !bd) return -1
    if (ad < bd) return -1 * direction
    if (ad > bd) return 1 * direction
    return 0
  })
}
