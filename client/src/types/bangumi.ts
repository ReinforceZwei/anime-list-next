export interface BangumiSubject {
  id: number
  name: string
  nameCn?: string
  summary?: string
  date?: string
  platform?: string
  episodes: number
  image?: string
  score: number
  rank: number
  ratingTotal: number
  nsfw: boolean
  tags: string[]
}
