import { Anchor, Center, Image, Modal, Stack, Text } from '@mantine/core'
import type { ContextModalProps } from '@/lib/modalStack'

export function AboutModal({ title, modalProps }: ContextModalProps) {
  return (
    <Modal title={title} {...modalProps}>
      <Stack align="center" gap="sm" py="md">
        <Center>
          <Image src="/Anime.png" alt="App Logo" w={80} h={80} />
        </Center>
        <Text fw={700} size="xl">
          動漫清單
        </Text>
        <Text size="sm" c="dimmed">
          版本：{__APP_VERSION__}
        </Text>
        <Text size="sm" c="dimmed">
          作者：{' '}
          <Anchor
            href="https://github.com/ReinforceZwei"
            target="_blank"
            rel="noopener noreferrer"
          >
            ReinforceZwei
          </Anchor>
        </Text>
        <Anchor
          href="https://github.com/ReinforceZwei/anime-list-next"
          target="_blank"
          rel="noopener noreferrer"
          size="sm"
        >
          GitHub
        </Anchor>
        <Text size="xs" c="dimmed" ta="center">
          季度資料來自{' '}
          <Anchor href="https://anibt.net" target="_blank" rel="noopener noreferrer">
            AniBT
          </Anchor>
          。Bangumi 與 TMDb 的對應使用{' '}
          <Anchor
            href="https://github.com/bangumi-data/bangumi-data"
            target="_blank"
            rel="noopener noreferrer"
          >
            bangumi-data
          </Anchor>
          （CC BY 4.0）。
        </Text>
      </Stack>
    </Modal>
  )
}
