import { pb, Collections } from '@/lib/pb'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import type {
  ApiKeyCreateInput,
  ApiKeyRecord,
  ApiKeyUpdateInput,
} from '@/types/apiKey'
import { showErrorNotification } from '@/lib/notifications'

export function useApiKeyMutation() {
  const userId = pb.authStore.record?.id
  const queryClient = useQueryClient()

  function invalidate() {
    return queryClient.invalidateQueries({
      queryKey: [Collections.ApiKeys, userId],
    })
  }

  const createMutation = useMutation({
    mutationFn: (input: ApiKeyCreateInput) => {
      if (!userId) {
        throw new Error('尚未登入')
      }
      // Omit permissions so the key inherits the global ceiling.
      const payload: Record<string, string> = {
        name: input.name,
        user: userId,
      }
      if (input.expires_at) {
        payload.expires_at = input.expires_at
      }
      return pb.collection<ApiKeyRecord>(Collections.ApiKeys).create(payload)
    },
    onSuccess: () => {
      void invalidate()
    },
    onError: showErrorNotification,
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, ...fields }: ApiKeyUpdateInput) =>
      pb.collection<ApiKeyRecord>(Collections.ApiKeys).update(id, fields),
    onSuccess: () => {
      void invalidate()
    },
    onError: showErrorNotification,
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => pb.collection(Collections.ApiKeys).delete(id),
    onSuccess: () => {
      void invalidate()
    },
    onError: showErrorNotification,
  })

  return { createMutation, updateMutation, deleteMutation }
}
