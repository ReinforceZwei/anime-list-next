export interface SeasonTitle {
  primary?: string
  chinese?: string
  chineseTraditional?: string
  english?: string
  japanese?: string
}

export interface SeasonTmdbRef {
  tmdbId: number
  tmdbSeasonNumber: number
  tmdbMediaType: 'tv' | 'movie'
}

export interface SeasonAnimeItem {
  bgmId: number
  title: SeasonTitle
  cover?: string
  premiereDate: string | null
  weekday: number | null
  episodes: number
  rating: number
  kind?: string
  tmdb: SeasonTmdbRef | null
}

export interface SeasonAnimeResponse {
  season: string
  currentSeason: string
  availableSeasons: string[]
  items: SeasonAnimeItem[]
  stale?: boolean
}
