import { useState } from 'react'
import {
  ActionIcon,
  Alert,
  Badge,
  Button,
  Center,
  Code,
  CopyButton,
  Group,
  Loader,
  Stack,
  Text,
  TextInput,
  Tooltip,
} from '@mantine/core'
import { DateTimePicker } from '@mantine/dates'
import { notifications } from '@mantine/notifications'
import { modals } from '@/lib/modalStack'
import {
  IconCheck,
  IconCopy,
  IconEdit,
  IconKey,
  IconPlayerPause,
  IconPlayerPlay,
  IconPlus,
  IconTrash,
} from '@tabler/icons-react'
import dayjs from 'dayjs'
import { useApiKeys } from '@/hooks/useApiKeys'
import { useApiKeyMutation } from '@/hooks/useApiKeyMutation'
import {
  hasApiKeyExpiry,
  isApiKeyExpired,
  toApiKeyExpiryValue,
} from '@/lib/apiKeyStatus'
import { formatDateTime } from '@/lib/dateUtils'
import type { ApiKeyRecord } from '@/types/apiKey'

function parsePickerValue(val: string | Date | null): Date | null {
  if (!val) return null
  if (val instanceof Date) return val
  const parsed = dayjs(val)
  return parsed.isValid() ? parsed.toDate() : null
}

function expiryPickerValue(expiresAt: string): Date | null {
  if (!hasApiKeyExpiry(expiresAt)) return null
  const parsed = dayjs(expiresAt)
  return parsed.isValid() ? parsed.toDate() : null
}

export function ApiKeysTab() {
  const { data: keys, isLoading } = useApiKeys()
  const { createMutation, updateMutation, deleteMutation } = useApiKeyMutation()

  const [name, setName] = useState('')
  const [expiresAt, setExpiresAt] = useState<Date | null>(null)
  const [createdKey, setCreatedKey] = useState<string | null>(null)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editName, setEditName] = useState('')
  const [editExpiresAt, setEditExpiresAt] = useState<Date | null>(null)

  function handleCreate() {
    const trimmed = name.trim()
    if (!trimmed) return
    createMutation.mutate(
      {
        name: trimmed,
        expires_at: toApiKeyExpiryValue(expiresAt),
      },
      {
        onSuccess: (record) => {
          setCreatedKey(record.key ?? null)
          setName('')
          setExpiresAt(null)
          notifications.show({
            message: 'API 金鑰已建立，請立即複製',
            color: 'teal',
          })
        },
      },
    )
  }

  function startEdit(key: ApiKeyRecord) {
    setEditingId(key.id)
    setEditName(key.name)
    setEditExpiresAt(expiryPickerValue(key.expires_at))
  }

  function cancelEdit() {
    setEditingId(null)
    setEditName('')
    setEditExpiresAt(null)
  }

  function saveEdit(key: ApiKeyRecord) {
    const trimmed = editName.trim()
    if (!trimmed) return
    updateMutation.mutate(
      {
        id: key.id,
        name: trimmed,
        expires_at: toApiKeyExpiryValue(editExpiresAt) ?? '',
      },
      {
        onSuccess: () => {
          cancelEdit()
          notifications.show({ message: 'API 金鑰已更新', color: 'teal' })
        },
      },
    )
  }

  function toggleDisabled(key: ApiKeyRecord) {
    updateMutation.mutate(
      { id: key.id, disabled: !key.disabled },
      {
        onSuccess: () => {
          notifications.show({
            message: key.disabled ? 'API 金鑰已重新啟用' : 'API 金鑰已停用',
            color: 'teal',
          })
        },
      },
    )
  }

  function confirmDelete(key: ApiKeyRecord) {
    modals.openConfirmModal({
      title: '刪除 API 金鑰',
      children: (
        <Text size="sm">
          確定要刪除「{key.name}」嗎？使用此金鑰的用戶端將立即無法存取。
        </Text>
      ),
      labels: { confirm: '刪除', cancel: '取消' },
      confirmProps: { color: 'red' },
      onConfirm: () =>
        deleteMutation.mutate(key.id, {
          onSuccess: () => {
            notifications.show({ message: 'API 金鑰已刪除', color: 'teal' })
          },
        }),
    })
  }

  return (
    <Stack>
      <div>
        <Text fw={500} size="sm" mb={4}>
          API 金鑰
        </Text>
        <Text size="xs" c="dimmed">
          供腳本或外部工具以 <Code>X-API-Key</Code>{' '}
          標頭存取你的資料。金鑰只會在建立時顯示一次。
        </Text>
      </div>

      {createdKey && (
        <Alert
          icon={<IconKey size="1em" />}
          color="yellow"
          variant="light"
          title="請立即複製此金鑰"
        >
          <Text size="xs" mb="xs">
            關閉或離開此頁後將無法再次查看完整金鑰。
          </Text>
          <Group gap="xs" wrap="nowrap" align="flex-start">
            <Code
              block
              style={{
                flex: 1,
                wordBreak: 'break-all',
                whiteSpace: 'pre-wrap',
              }}
            >
              {createdKey}
            </Code>
            <CopyButton value={createdKey}>
              {({ copied, copy }) => (
                <Tooltip label={copied ? '已複製' : '複製'}>
                  <ActionIcon
                    variant="default"
                    onClick={copy}
                    aria-label="複製 API 金鑰"
                  >
                    {copied ? (
                      <IconCheck size="1em" />
                    ) : (
                      <IconCopy size="1em" />
                    )}
                  </ActionIcon>
                </Tooltip>
              )}
            </CopyButton>
          </Group>
          <Button
            mt="sm"
            size="xs"
            variant="default"
            type="button"
            onClick={() => setCreatedKey(null)}
          >
            我已複製
          </Button>
        </Alert>
      )}

      <Stack gap="xs">
        <TextInput
          label="名稱"
          placeholder="例如：家用腳本"
          value={name}
          maxLength={100}
          onChange={(event) => setName(event.currentTarget.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter') event.preventDefault()
          }}
        />
        <DateTimePicker
          label="到期時間"
          placeholder="選擇日期與時間"
          description="留空表示永不到期"
          clearable
          value={expiresAt}
          onChange={(val) => setExpiresAt(parsePickerValue(val))}
        />
        <Group justify="flex-end">
          <Button
            type="button"
            leftSection={<IconPlus size="1em" />}
            onClick={handleCreate}
            loading={createMutation.isPending}
            disabled={!name.trim()}
          >
            建立金鑰
          </Button>
        </Group>
      </Stack>

      {isLoading ? (
        <Center py="md">
          <Loader size="sm" />
        </Center>
      ) : !keys || keys.length === 0 ? (
        <Center py="md">
          <Text size="sm" c="dimmed">
            尚無 API 金鑰。
          </Text>
        </Center>
      ) : (
        <Stack gap={4}>
          {keys.map((key) => {
            const expired = isApiKeyExpired(key.expires_at)
            const isEditing = editingId === key.id
            return (
              <Stack
                key={key.id}
                gap="xs"
                px="sm"
                py="xs"
                style={{
                  borderRadius: 'var(--mantine-radius-sm)',
                  border: '1px solid var(--mantine-color-default-border)',
                }}
              >
                {isEditing ? (
                  <>
                    <TextInput
                      label="名稱"
                      value={editName}
                      maxLength={100}
                      onChange={(event) =>
                        setEditName(event.currentTarget.value)
                      }
                      onKeyDown={(event) => {
                        if (event.key === 'Enter') event.preventDefault()
                      }}
                    />
                    <DateTimePicker
                      label="到期時間"
                      placeholder="選擇日期與時間"
                      clearable
                      value={editExpiresAt}
                      onChange={(val) =>
                        setEditExpiresAt(parsePickerValue(val))
                      }
                    />
                    <Group justify="flex-end" gap="xs">
                      <Button
                        type="button"
                        size="xs"
                        variant="default"
                        onClick={cancelEdit}
                      >
                        取消
                      </Button>
                      <Button
                        type="button"
                        size="xs"
                        loading={
                          updateMutation.isPending &&
                          updateMutation.variables?.id === key.id
                        }
                        disabled={!editName.trim()}
                        onClick={() => saveEdit(key)}
                      >
                        儲存
                      </Button>
                    </Group>
                  </>
                ) : (
                  <Group
                    justify="space-between"
                    wrap="nowrap"
                    align="flex-start"
                  >
                    <Stack gap={4} style={{ flex: 1, minWidth: 0 }}>
                      <Group gap="xs">
                        <Text size="sm" fw={500} lineClamp={1}>
                          {key.name}
                        </Text>
                        {key.disabled && (
                          <Badge size="xs" variant="light" color="gray">
                            已停用
                          </Badge>
                        )}
                        {expired && (
                          <Badge size="xs" variant="light" color="red">
                            已過期
                          </Badge>
                        )}
                      </Group>
                      <Text size="xs" c="dimmed">
                        前綴 {key.key_prefix || 'ani_'} · 建立於{' '}
                        {formatDateTime(key.created)}
                        {hasApiKeyExpiry(key.expires_at)
                          ? ` · 到期 ${formatDateTime(key.expires_at)}`
                          : ' · 永不到期'}
                      </Text>
                    </Stack>
                    <Group gap={4} style={{ flexShrink: 0 }}>
                      <ActionIcon
                        variant="subtle"
                        size="sm"
                        aria-label="重新命名或變更到期時間"
                        onClick={() => startEdit(key)}
                      >
                        <IconEdit size="1em" />
                      </ActionIcon>
                      <ActionIcon
                        variant="subtle"
                        size="sm"
                        aria-label={key.disabled ? '重新啟用金鑰' : '停用金鑰'}
                        loading={
                          updateMutation.isPending &&
                          updateMutation.variables?.id === key.id &&
                          updateMutation.variables?.disabled !== undefined
                        }
                        onClick={() => toggleDisabled(key)}
                      >
                        {key.disabled ? (
                          <IconPlayerPlay size="1em" />
                        ) : (
                          <IconPlayerPause size="1em" />
                        )}
                      </ActionIcon>
                      <ActionIcon
                        variant="subtle"
                        size="sm"
                        color="red"
                        aria-label="刪除金鑰"
                        loading={
                          deleteMutation.isPending &&
                          deleteMutation.variables === key.id
                        }
                        onClick={() => confirmDelete(key)}
                      >
                        <IconTrash size="1em" />
                      </ActionIcon>
                    </Group>
                  </Group>
                )}
              </Stack>
            )
          })}
        </Stack>
      )}
    </Stack>
  )
}
