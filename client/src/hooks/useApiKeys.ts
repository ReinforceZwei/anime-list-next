import { pb, Collections } from '@/lib/pb'
import type { ApiKeyRecord } from '@/types/apiKey'
import { useQuery } from '@tanstack/react-query'

export function useApiKeys() {
  const userId = pb.authStore.record?.id

  return useQuery({
    queryKey: [Collections.ApiKeys, userId],
    queryFn: () =>
      pb
        .collection<ApiKeyRecord>(Collections.ApiKeys)
        .getFullList({ sort: '-created' }),
    enabled: pb.authStore.isValid && !!userId,
    refetchOnMount: 'always',
  })
}
