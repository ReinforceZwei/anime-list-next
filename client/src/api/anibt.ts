import { ClientResponseError } from 'pocketbase'
import { pb } from '@/lib/pb'
import type { SeasonAnimeResponse } from '@/types/season'

export async function fetchSeasonAnime(
  season?: string,
): Promise<SeasonAnimeResponse> {
  try {
    return await pb.send<SeasonAnimeResponse>('/api/anibt/seasons', {
      query: season ? { season } : {},
    })
  } catch (err) {
    if (err instanceof ClientResponseError) {
      const data = err.data as Partial<SeasonAnimeResponse> | undefined
      if (data && Array.isArray(data.items) && data.season) {
        return {
          season: data.season,
          currentSeason: data.currentSeason ?? data.season,
          availableSeasons: data.availableSeasons ?? [],
          items: data.items,
          stale: true,
        }
      }
      if (err.status === 429) {
        throw new Error('AniBT 請求過於頻繁，請稍後再試')
      }
      if (err.status === 400) {
        throw new Error('季度格式不正確')
      }
      if (err.status === 502) {
        throw new Error('目前無法取得季度資料')
      }
    }
    throw err
  }
}
