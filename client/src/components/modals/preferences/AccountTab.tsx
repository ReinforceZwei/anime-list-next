import { useEffect, useRef, useState } from 'react'
import {
  Avatar,
  Button,
  FileButton,
  Group,
  Stack,
  Text,
  TextInput,
} from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { IconTrash, IconUpload } from '@tabler/icons-react'
import { pb } from '@/lib/pb'
import { useAuthRecord } from '@/hooks/useAuthRecord'
import { useAccountMutation } from '@/hooks/useAccountMutation'

const ACCEPT = 'image/jpeg,image/png,image/webp,image/gif'
const MAX_BYTES = 5 * 1024 * 1024

export function AccountTab() {
  const user = useAuthRecord()
  const { saveMutation } = useAccountMutation()
  const resetRef = useRef<() => void>(null)

  const [name, setName] = useState(user?.name ?? '')
  const [file, setFile] = useState<File | null>(null)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [removeAvatar, setRemoveAvatar] = useState(false)
  const [fileError, setFileError] = useState<string | null>(null)

  useEffect(
    () => () => {
      if (previewUrl) URL.revokeObjectURL(previewUrl)
    },
    [previewUrl],
  )

  const savedAvatarUrl =
    user?.avatar && !removeAvatar ? pb.files.getURL(user, user.avatar) : null
  const avatarUrl = previewUrl ?? savedAvatarUrl
  const displayName = name.trim() || user?.email || '使用者'
  const dirty =
    name.trim() !== (user?.name ?? '') || file !== null || removeAvatar

  function handleFileChange(next: File | null) {
    if (previewUrl) URL.revokeObjectURL(previewUrl)
    if (!next) {
      setFile(null)
      setPreviewUrl(null)
      return
    }
    if (next.size > MAX_BYTES) {
      setFile(null)
      setPreviewUrl(null)
      setFileError('圖片需小於 5MB')
      resetRef.current?.()
      return
    }
    setFileError(null)
    setRemoveAvatar(false)
    setFile(next)
    setPreviewUrl(URL.createObjectURL(next))
  }

  function handleRemoveAvatar() {
    if (previewUrl) URL.revokeObjectURL(previewUrl)
    setFile(null)
    setPreviewUrl(null)
    setRemoveAvatar(Boolean(user?.avatar))
    setFileError(null)
    resetRef.current?.()
  }

  function handleSave() {
    const trimmed = name.trim()
    if (!trimmed) return
    saveMutation.mutate(
      {
        name: trimmed,
        avatar: file,
        removeAvatar: removeAvatar && !file,
      },
      {
        onSuccess: () => {
          if (previewUrl) URL.revokeObjectURL(previewUrl)
          setName(trimmed)
          setFile(null)
          setPreviewUrl(null)
          setRemoveAvatar(false)
          resetRef.current?.()
          notifications.show({ message: '帳號資料已更新', color: 'teal' })
        },
      },
    )
  }

  return (
    <Stack>
      <Group align="center" wrap="nowrap">
        <Avatar
          src={avatarUrl}
          name={displayName}
          color="initials"
          radius="xl"
          size={72}
          alt=""
        />
        <Stack gap="xs">
          <Group gap="xs">
            <FileButton
              resetRef={resetRef}
              onChange={handleFileChange}
              accept={ACCEPT}
            >
              {(props) => (
                <Button
                  {...props}
                  leftSection={<IconUpload size="1em" />}
                  variant="default"
                >
                  上傳頭像
                </Button>
              )}
            </FileButton>
            {(avatarUrl || user?.avatar) && (
              <Button
                leftSection={<IconTrash size="1em" />}
                variant="default"
                color="red"
                onClick={handleRemoveAvatar}
              >
                移除頭像
              </Button>
            )}
          </Group>
          <Text size="xs" c="dimmed">
            支援 JPEG、PNG、WebP、GIF（上限 5MB）
          </Text>
          {fileError && (
            <Text size="xs" c="red">
              {fileError}
            </Text>
          )}
        </Stack>
      </Group>

      <TextInput
        label="名稱"
        placeholder="顯示名稱"
        description="顯示在選單中的名稱"
        value={name}
        onChange={(event) => setName(event.currentTarget.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter') event.preventDefault()
        }}
        error={name.trim() ? null : '請輸入名稱'}
      />
      <TextInput
        label="電子郵件"
        value={user?.email ?? ''}
        disabled
        description="登入用的電子郵件目前無法在此變更"
      />

      <Group justify="flex-end">
        <Button
          type="button"
          onClick={handleSave}
          loading={saveMutation.isPending}
          disabled={!dirty || !name.trim()}
        >
          儲存帳號
        </Button>
      </Group>
    </Stack>
  )
}
