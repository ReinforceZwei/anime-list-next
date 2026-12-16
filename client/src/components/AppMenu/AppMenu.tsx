import { ActionIcon, Menu, useMantineColorScheme } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { modals } from '@/lib/modalStack'
import {
  IconHistory,
  IconInfoCircle,
  IconList,
  IconLogout,
  IconMenu2,
  IconMoon,
  IconRefresh,
  IconSettings,
  IconSparkles,
  IconSun,
  IconTag,
} from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import classes from './AppMenu.module.css'
import glass from '@/components/Glass.module.css'

export default function AppMenu() {
  const { colorScheme, toggleColorScheme } = useMantineColorScheme()
  const isDark = colorScheme === 'dark'
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  async function handleRefresh() {
    await queryClient.refetchQueries()
    notifications.show({ message: '資料已重新整理', color: 'teal' })
  }

  return (
    <Menu classNames={{ dropdown: classes.dropdown }}>
      <Menu.Target>
        <ActionIcon
          variant="white"
          size="lg"
          radius="xl"
          className={glass.roundButton}
          style={(theme) => ({ boxShadow: theme.shadows.md })}
          aria-label="選單"
        >
          <IconMenu2 />
        </ActionIcon>
      </Menu.Target>
      <Menu.Dropdown>
        <Menu.Item
          leftSection={<IconList size="1em" />}
          onClick={() => navigate({ to: '/' })}
        >
          清單
        </Menu.Item>
        <Menu.Item
          leftSection={<IconSparkles size="1em" />}
          onClick={() => navigate({ to: '/seasons' })}
        >
          新番
        </Menu.Item>
        <Menu.Item
          leftSection={<IconRefresh size="1em" />}
          onClick={handleRefresh}
        >
          重新整理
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
          onClick={() =>
            modals.openContextModal({
              modal: 'preferences',
              title: '偏好設定',
              innerProps: {},
            })
          }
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
