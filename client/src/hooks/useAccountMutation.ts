import { useMutation } from '@tanstack/react-query'
import { pb, Collections } from '@/lib/pb'
import { showErrorNotification } from '@/lib/notifications'
import type { UserRecord } from '@/types/anime'

export interface AccountUpdateInput {
  name: string
  avatar?: File | null
  removeAvatar?: boolean
}

export function useAccountMutation() {
  const saveMutation = useMutation({
    mutationFn: async ({ name, avatar, removeAvatar }: AccountUpdateInput) => {
      const userId = pb.authStore.record?.id
      if (!userId) {
        throw new Error('尚未登入')
      }

      if (avatar || removeAvatar) {
        const fd = new FormData()
        fd.append('name', name)
        if (avatar) {
          fd.append('avatar', avatar)
        } else {
          fd.append('avatar', '')
        }
        return pb.collection<UserRecord>(Collections.Users).update(userId, fd)
      }

      return pb
        .collection<UserRecord>(Collections.Users)
        .update(userId, { name })
    },
    onError: showErrorNotification,
  })

  return { saveMutation }
}
