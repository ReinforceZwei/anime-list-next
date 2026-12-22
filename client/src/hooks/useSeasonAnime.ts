import { useQuery } from '@tanstack/react-query'
import { fetchSeasonAnime } from '@/api/anibt'

export function useSeasonAnime(season?: string) {
  return useQuery({
    queryKey: ['anibt', 'seasons', season ?? ''],
    queryFn: () => fetchSeasonAnime(season),
    staleTime: 60 * 1000,
  })
}
