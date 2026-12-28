import {
  ActionIcon,
  Avatar,
  Indicator,
  Menu,
  Text,
  useMantineColorScheme,
} from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { modals } from '@/lib/modalStack'
import {
  IconCalendar,
  IconDownload,
  IconHistory,
  IconInfoCircle,
  IconLogout,
  IconMenu2,
  IconMoon,
  IconRefresh,
  IconSettings,
  IconSun,
  IconTag,
} from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import classes from './AppMenu.module.css'
import glass from '@/components/Glass.module.css'
import { pb } from '@/lib/pb'
import { useAuthRecord } from '@/hooks/useAuthRecord'
import { usePwaUpdate } from '@/lib/pwaUpdate'

export default function AppMenu() {
  const { colorScheme, toggleColorScheme } = useMantineColorScheme()
  const isDark = colorScheme === 'dark'
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { needRefresh, updateApp } = usePwaUpdate()

  async function handleRefresh() {
    await queryClient.refetchQueries()
    notifications.show({ message: '資料已重新整理', color: 'teal' })
  }

  const user = useAuthRecord()
  const displayName =
    (typeof user?.name === 'string' && user.name.trim()) ||
    (typeof user?.email === 'string' && user.email) ||
    '使用者'
  const email = typeof user?.email === 'string' ? user.email : ''
  const avatarUrl =
    user && typeof user.avatar === 'string' && user.avatar
      ? pb.files.getURL(user, user.avatar)
      : null

  function openPreferences(initialTab?: string) {
    modals.openContextModal({
      modal: 'preferences',
      title: '偏好設定',
      innerProps: initialTab ? { initialTab } : {},
    })
  }

  return (
    <Menu width={240} classNames={{ dropdown: classes.dropdown }}>
      <Indicator
        disabled={!needRefresh}
        size={8}
        offset={3}
        color="red"
        aria-hidden
      >
        <Menu.Target>
          <ActionIcon
            variant="white"
            size="lg"
            radius="xl"
            className={glass.roundButton}
            style={(theme) => ({ boxShadow: theme.shadows.md })}
            aria-label={needRefresh ? '選單，有新版本' : '選單'}
          >
            <IconMenu2 />
          </ActionIcon>
        </Menu.Target>
      </Indicator>
      <Menu.Dropdown>
        <Menu.Item
          className={classes.accountItem}
          leftSection={
            <Avatar
              src={avatarUrl}
              name={displayName}
              color="initials"
              radius="xl"
              size={36}
              alt=""
            />
          }
          onClick={() => openPreferences('account')}
        >
          <Text size="sm" fw={600} truncate>
            {displayName}
          </Text>
          {email && email !== displayName && (
            <Text size="xs" c="dimmed" truncate>
              {email}
            </Text>
          )}
        </Menu.Item>
        <Menu.Divider />
        {needRefresh && (
          <Menu.Item
            leftSection={<IconDownload size="1em" />}
            color="primary"
            onClick={updateApp}
          >
            更新應用
          </Menu.Item>
        )}
        <Menu.Item
          leftSection={<IconRefresh size="1em" />}
          onClick={handleRefresh}
        >
          重新整理
        </Menu.Item>
        <Menu.Item
          leftSection={<IconCalendar size="1em" />}
          onClick={() => navigate({ to: '/season' })}
        >
          季度新番
        </Menu.Item>
        <Menu.Item
          leftSection={
            isDark ? <IconSun size="1em" /> : <IconMoon size="1em" />
          }
          onClick={toggleColorScheme}
        >
          {isDark ? '淺色模式' : '深色模式'}
        </Menu.Item>
        <Menu.Item
          leftSection={<IconTag size="1em" />}
          onClick={() =>
            modals.openContextModal({
              modal: 'manageTags',
              title: '管理標籤',
              innerProps: {},
            })
          }
        >
          標籤
        </Menu.Item>
        <Menu.Item
          leftSection={<IconHistory size="1em" />}
          onClick={() =>
            modals.openContextModal({
              modal: 'auditHistory',
              title: '編輯紀錄',
              innerProps: {},
            })
          }
        >
          編輯紀錄
        </Menu.Item>
        <Menu.Item
          leftSection={<IconSettings size="1em" />}
          onClick={() => openPreferences()}
        >
          設定
        </Menu.Item>
        <Menu.Item
          leftSection={<IconInfoCircle size="1em" />}
          onClick={() =>
            modals.openContextModal({
              modal: 'about',
              title: '關於',
              innerProps: {},
            })
          }
        >
          關於
        </Menu.Item>
        <Menu.Item
          leftSection={<IconLogout size="1em" />}
          color="red"
          onClick={() => navigate({ to: '/logout' })}
        >
          登出
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}
