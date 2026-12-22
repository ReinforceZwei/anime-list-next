import { ActionIcon, Tooltip } from '@mantine/core'
import { IconDatabase } from '@tabler/icons-react'
import { modals } from '@/lib/modalStack'
import { useInfoCard } from './InfoCardContext'
import { getDisplayTitle } from '@/lib/animeUtils'

export default function InfoCardTmdbButton() {
  const { anime, hasTmdbId } = useInfoCard()
  const tmdbMediaType =
    anime?.tmdbMediaType === 'tv' || anime?.tmdbMediaType === 'movie'
      ? anime.tmdbMediaType
      : null
  const canShowTmdb = hasTmdbId && !!anime?.tmdbId && !!tmdbMediaType
  const bangumiId = anime?.bangumiId || null

  if (!canShowTmdb && !bangumiId) return null

  function handleClick() {
    if (!anime) return
    modals.openContextModal({
      modal: 'tmdbMetadata',
      title: '詳細資料',
      innerProps: {
        tmdbId: canShowTmdb ? anime.tmdbId : undefined,
        tmdbMediaType: canShowTmdb ? tmdbMediaType : undefined,
        bangumiId: bangumiId ?? undefined,
        title: getDisplayTitle(anime),
        tmdbSeasonNumber: anime.tmdbSeasonNumber,
      },
    })
  }

  return (
    <Tooltip label="詳細資料" withArrow events={{ hover: true, focus: true, touch: false }}>
      <ActionIcon
        radius="xl"
        size="lg"
        variant="filled"
        color="teal"
        onClick={handleClick}
        aria-label="詳細資料"
      >
        <IconDatabase size="1em" />
      </ActionIcon>
    </Tooltip>
  )
}
