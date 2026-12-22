import { useQuery } from '@tanstack/react-query'
import { fetchBangumiSubject } from '@/api/bangumi'
import type { BangumiSubject } from '@/types/bangumi'

export function useBangumiSubject(id: number | null) {
  return useQuery<BangumiSubject>({
    queryKey: ['bangumi', 'subject', id],
    queryFn: () => fetchBangumiSubject(id!),
    enabled: !!id,
    staleTime: 1000 * 60 * 60,
  })
}
