import { ClientResponseError } from 'pocketbase'
import { pb } from '@/lib/pb'
import type { BangumiSubject } from '@/types/bangumi'

export async function fetchBangumiSubject(id: number): Promise<BangumiSubject> {
  try {
    return await pb.send<BangumiSubject>('/api/bangumi/subject', {
      query: { id },
    })
  } catch (err) {
    if (err instanceof ClientResponseError) {
      if (err.status === 404) {
        throw new Error('找不到這個 Bangumi 條目')
      }
      if (err.status === 429) {
        throw new Error('Bangumi 請求過於頻繁，請稍後再試')
      }
      if (err.status === 400) {
        throw new Error('Bangumi 編號不正確')
      }
      throw new Error('目前無法取得 Bangumi 資料')
    }
    throw err
  }
}
