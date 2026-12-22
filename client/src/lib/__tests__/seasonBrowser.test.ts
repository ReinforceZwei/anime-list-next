import { describe, expect, it } from 'vitest'
import type { AnimeRecord } from '@/types/anime'
import type { SeasonAnimeItem } from '@/types/season'
import { groupSeasonItems, seasonListState, sortSeasonLabels } from '@/lib/seasonBrowser'

function record(partial: Partial<AnimeRecord> & { id: string }): AnimeRecord {
  return {
    collectionId: 'animes',
    collectionName: 'animes',
    created: '',
    updated: '',
    userId: 'u',
    ...partial,
  }
}

function item(partial: Partial<SeasonAnimeItem> & { bgmId: number }): SeasonAnimeItem {
  return {
    title: { primary: 'T' },
    premiereDate: null,
    weekday: null,
    episodes: 0,
    rating: 0,
    tmdb: null,
    ...partial,
  }
}

describe('seasonListState', () => {
  const records = [
    record({ id: 'a', bangumiId: 10, tmdbId: 1, tmdbMediaType: 'tv', tmdbSeasonNumber: 1 }),
    record({ id: 'b', tmdbId: 2, tmdbMediaType: 'tv', tmdbSeasonNumber: 2 }),
    record({ id: 'c', bangumiId: 30, tmdbId: 3, tmdbMediaType: 'movie' }),
  ]

  it('matches bangumiId before the TMDb key', () => {
    expect(
      seasonListState(records, {
        bgmId: 10,
        tmdb: { tmdbId: 999, tmdbMediaType: 'tv', tmdbSeasonNumber: 1 },
      }),
    ).toBe('present')
  })

  it('backfills a TMDb match that has no bangumiId', () => {
    expect(
      seasonListState(records, {
        bgmId: 20,
        tmdb: { tmdbId: 2, tmdbMediaType: 'tv', tmdbSeasonNumber: 2 },
      }),
    ).toBe('backfill')
  })

  it('does not treat a different Bangumi entry on the same TMDb title as a duplicate', () => {
    expect(
      seasonListState(records, {
        bgmId: 40,
        tmdb: { tmdbId: 3, tmdbMediaType: 'movie', tmdbSeasonNumber: 0 },
      }),
    ).toBe('absent')
  })
})

describe('sortSeasonLabels', () => {
  it('puts the latest season first', () => {
    expect(
      sortSeasonLabels([
        '2025秋',
        '2026冬',
        '2026春',
        '2026夏',
        '2026秋',
        '2027冬',
        '2027春',
        '2027夏',
        '2027秋',
      ]),
    ).toEqual([
      '2027秋',
      '2027夏',
      '2027春',
      '2027冬',
      '2026秋',
      '2026夏',
      '2026春',
      '2026冬',
      '2025秋',
    ])
  })
})

describe('groupSeasonItems', () => {
  it('orders Monday through Sunday and leaves null weekdays unscheduled', () => {
    const items = [
      item({ bgmId: 1, weekday: 0, premiereDate: '2026-10-04', title: { primary: '日' } }),
      item({ bgmId: 2, weekday: null, premiereDate: '2026-10-01', title: { primary: '未' } }),
      item({ bgmId: 3, weekday: 1, premiereDate: '2026-10-08', title: { primary: '一晚' } }),
      item({ bgmId: 4, weekday: 1, premiereDate: '2026-10-01', title: { primary: '一早' } }),
    ]
    const groups = groupSeasonItems(items, 'weekday', 'premiereDate', 'asc')
    expect(groups.map((group) => group.label)).toEqual(['週一', '週日', '未排播'])
    expect(groups[0].items.map((entry) => entry.bgmId)).toEqual([4, 3])
  })

  it('keeps an empty premiere date last when sorting descending', () => {
    const items = [
      item({ bgmId: 1, premiereDate: null, title: { primary: '空' } }),
      item({ bgmId: 2, premiereDate: '2026-01-01', title: { primary: '早' } }),
      item({ bgmId: 3, premiereDate: '2026-12-01', title: { primary: '晚' } }),
    ]
    const [group] = groupSeasonItems(items, 'none', 'premiereDate', 'desc')
    expect(group.items.map((entry) => entry.bgmId)).toEqual([3, 2, 1])
  })
})
