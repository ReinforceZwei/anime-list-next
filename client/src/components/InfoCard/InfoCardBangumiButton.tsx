import { ActionIcon, Tooltip } from '@mantine/core'
import { IconBook } from '@tabler/icons-react'
import { useInfoCard } from './InfoCardContext'

export default function InfoCardBangumiButton() {
  const { anime } = useInfoCard()
  if (!anime?.bangumiId) return null

  return (
    <Tooltip label="在 Bangumi 開啟" withArrow events={{ hover: true, focus: true, touch: false }}>
      <ActionIcon
        component="a"
        href={`https://bgm.tv/subject/${anime.bangumiId}`}
        target="_blank"
        rel="noopener noreferrer"
        radius="xl"
        size="lg"
        variant="filled"
        color="pink"
        aria-label="在 Bangumi 開啟"
      >
        <IconBook size="1em" />
      </ActionIcon>
    </Tooltip>
  )
}
