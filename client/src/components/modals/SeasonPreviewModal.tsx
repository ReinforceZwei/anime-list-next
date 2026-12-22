import { useMemo, useState } from 'react'
import {
  Badge,
  Button,
  Group,
  Image,
  Loader,
  Modal,
  ScrollArea,
  Stack,
  Text,
} from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { ContextModalProps } from '@/lib/modalStack'
import { modals } from '@/lib/modalStack'
import { pb, Collections } from '@/lib/pb'
import { showErrorNotification } from '@/lib/notifications'
import { seasonItemTitle, seasonListState, seasonSearchQuery } from '@/lib/seasonBrowser'
import { ensureSeasonTag } from '@/lib/seasonTag'
import { useAnimeList } from '@/hooks/useAnimeList'
import { useTmdbDetail } from '@/hooks/useTmdb'
import { useUserPreferences } from '@/hooks/useUserPreferences'
import type { AnimeRecord, TagRecord } from '@/types/anime'
import type { SeasonAnimeItem, SeasonTmdbRef } from '@/types/season'

type SeasonPreviewInnerProps = {
  item: SeasonAnimeItem
  seasonLabel: string
}

export function SeasonPreviewModal({
  context,
  id,
  innerProps,
  title,
  modalProps,
}: ContextModalProps<SeasonPreviewInnerProps>) {
  const { item, seasonLabel } = innerProps
  const { data: animeList } = useAnimeList()
  const { data: prefs } = useUserPreferences()
  const queryClient = useQueryClient()
  const userId = pb.authStore.record?.id

  const tmdb = item.tmdb
  const [seasonOverride, setSeasonOverride] = useState<number | null>(
    tmdb?.tmdbMediaType === 'tv' ? tmdb.tmdbSeasonNumber : null,
  )

  const { data: detail, isFetching, isError } = useTmdbDetail(
    tmdb?.tmdbMediaType ?? null,
    tmdb?.tmdbId ?? null,
  )

  const seasonNumber = useMemo(() => {
    if (!detail || detail.mediaType !== 'tv') return seasonOverride
    if (
      seasonOverride != null &&
      detail.seasons.some((season) => season.season_number === seasonOverride)
    ) {
      return seasonOverride
    }
    const preferred = tmdb?.tmdbMediaType === 'tv' ? tmdb.tmdbSeasonNumber : undefined
    const next =
      detail.seasons.find((season) => season.season_number === preferred) ??
      detail.seasons.find((season) => season.season_number > 0) ??
      detail.seasons[0]
    return next?.season_number ?? null
  }, [detail, tmdb, seasonOverride])

  const chosen = useMemo<SeasonTmdbRef | null>(() => {
    if (!tmdb) return null
    if (tmdb.tmdbMediaType === 'movie') {
      return { ...tmdb, tmdbSeasonNumber: 0 }
    }
    if (seasonNumber == null) return null
    return { ...tmdb, tmdbSeasonNumber: seasonNumber }
  }, [tmdb, seasonNumber])

  const listState = seasonListState(animeList ?? [], {
    bgmId: item.bgmId,
    tmdb: chosen,
  })

  const saveMutation = useMutation({
    mutationFn: async () => {
      if (!userId) throw new Error('未登入')
      if (!chosen) throw new Error('尚未選擇 TMDb 作品')
      const records =
        queryClient.getQueryData<AnimeRecord[]>([Collections.Animes, userId]) ??
        animeList ??
        []
      const state = seasonListState(records, {
        bgmId: item.bgmId,
        tmdb: chosen,
      })
      if (state === 'present') {
        const existing =
          records.find((record) => record.bangumiId === item.bgmId) ?? null
        return { record: existing, backfill: false }
      }
      if (state === 'backfill') {
        const match = records.find(
          (record) =>
            !record.bangumiId &&
            record.tmdbId === chosen.tmdbId &&
            record.tmdbMediaType === chosen.tmdbMediaType &&
            (chosen.tmdbMediaType === 'movie' ||
              (record.tmdbSeasonNumber ?? 0) === chosen.tmdbSeasonNumber),
        )
        if (!match) throw new Error('找不到可補上的紀錄')
        const record = await pb
          .collection<AnimeRecord>(Collections.Animes)
          .update(match.id, { bangumiId: item.bgmId })
        return { record, backfill: true }
      }

      let tags: string[] | undefined
      if (prefs?.attachSeasonTag !== false && seasonLabel) {
        const tag = await ensureSeasonTag(userId, seasonLabel)
        queryClient.setQueryData<TagRecord[]>([Collections.Tags, userId], (old) =>
          (old ?? []).some((entry) => entry.id === tag.id)
            ? (old ?? [])
            : [...(old ?? []), tag],
        )
        tags = [tag.id]
      }

      const record = await pb.collection<AnimeRecord>(Collections.Animes).create({
        userId,
        tmdbId: chosen.tmdbId,
        tmdbMediaType: chosen.tmdbMediaType,
        tmdbSeasonNumber:
          chosen.tmdbMediaType === 'tv' ? chosen.tmdbSeasonNumber : 0,
        bangumiId: item.bgmId,
        ...(tags ? { tags } : {}),
      })
      return { record, backfill: false }
    },
    onSuccess: ({ record, backfill }) => {
      if (record) {
        queryClient.setQueryData<AnimeRecord[]>(
          [Collections.Animes, userId],
          (old) => {
            if (!old) return [record]
            const index = old.findIndex((entry) => entry.id === record.id)
            if (index === -1) return [...old, record]
            const next = old.slice()
            next[index] = record
            return next
          },
        )
      }
      notifications.show({
        message: backfill ? '已補上 Bangumi ID' : '已加入清單',
        color: 'teal',
      })
      context.closeModal(id)
    },
    onError: showErrorNotification,
  })

  async function handleSearchSaved(animeId: string) {
    try {
      if (userId && prefs?.attachSeasonTag !== false && seasonLabel) {
        const tag = await ensureSeasonTag(userId, seasonLabel)
        queryClient.setQueryData<TagRecord[]>([Collections.Tags, userId], (old) =>
          (old ?? []).some((entry) => entry.id === tag.id)
            ? (old ?? [])
            : [...(old ?? []), tag],
        )
        const cached = queryClient
          .getQueryData<AnimeRecord[]>([Collections.Animes, userId])
          ?.find((record) => record.id === animeId)
        const current =
          cached ??
          (await pb.collection<AnimeRecord>(Collections.Animes).getOne(animeId))
        if (!current) throw new Error('找不到剛建立的紀錄')
        const tags = current.tags ?? []
        if (!tags.includes(tag.id)) {
          const record = await pb
            .collection<AnimeRecord>(Collections.Animes)
            .update(animeId, { tags: [...tags, tag.id] })
          queryClient.setQueryData<AnimeRecord[]>(
            [Collections.Animes, userId],
            (old) => old?.map((entry) => (entry.id === record.id ? record : entry)),
          )
        }
      }
    } catch (error) {
      showErrorNotification(error)
    }
    context.closeModal(id)
  }

  function openSearch() {
    modals.openContextModal({
      modal: 'tmdbSearch',
      title: '搜尋 TMDb',
      innerProps: {
        mode: 'create' as const,
        initialQuery: seasonSearchQuery(item),
        onSaved: (animeId: string) => {
          void handleSearchSaved(animeId)
        },
      },
    })
  }

  const selectedSeason =
    detail?.mediaType === 'tv'
      ? detail.seasons.find((season) => season.season_number === seasonNumber)
      : undefined
  const poster =
    selectedSeason?.poster_path || detail?.poster_path || item.cover || undefined
  const displayTitle =
    detail?.mediaType === 'tv'
      ? detail.name
      : detail?.mediaType === 'movie'
        ? detail.title
        : seasonItemTitle(item)
  const year = (
    selectedSeason?.air_date ||
    (detail?.mediaType === 'tv'
      ? detail.first_air_date
      : detail?.mediaType === 'movie'
        ? detail.release_date
        : item.premiereDate) ||
    ''
  ).slice(0, 4)

  return (
    <Modal title={title} size="lg" {...modalProps}>
      <Stack>
        <Group align="flex-start" wrap="nowrap">
          <Image
            src={poster}
            fallbackSrc="https://placehold.co/120x180?text=?"
            w={120}
            h={180}
            radius="sm"
            fit="cover"
            alt=""
          />
          <Stack gap={6} style={{ flex: 1, minWidth: 0 }}>
            <Text fw={700} size="lg" lh={1.3}>
              {displayTitle}
            </Text>
            <Text size="sm" c="dimmed">
              {seasonItemTitle(item)}
            </Text>
            <Group gap="xs">
              {detail && (
                <Badge variant="light" color={detail.mediaType === 'tv' ? 'blue' : 'grape'}>
                  {detail.mediaType === 'tv' ? '電視劇' : '電影'}
                </Badge>
              )}
              {year && (
                <Text size="sm" c="dimmed">
                  {year}
                </Text>
              )}
              {selectedSeason && (
                <Text size="sm" c="dimmed">
                  {selectedSeason.name} · {selectedSeason.episode_count} 集
                </Text>
              )}
              {detail?.mediaType === 'movie' && detail.runtime > 0 && (
                <Text size="sm" c="dimmed">
                  {detail.runtime} 分鐘
                </Text>
              )}
            </Group>
            {!tmdb && (
              <Text size="sm">
                沒有現成的 TMDb 對應。搜尋找到後會直接建立紀錄；找不到可以手動新增。
              </Text>
            )}
            {listState === 'backfill' && (
              <Text size="sm">
                清單裡已有這部 TMDb 作品，但還沒有 Bangumi ID。確認後會補上編號，不會新增一筆。
              </Text>
            )}
            {listState === 'present' && (
              <Text size="sm" c="teal">
                這部已經在清單裡。
              </Text>
            )}
          </Stack>
        </Group>

        {isFetching && (
          <Group justify="center" py="md">
            <Loader size="sm" />
          </Group>
        )}
        {isError && <Text c="red" size="sm">無法讀取 TMDb 資料</Text>}

        {detail?.mediaType === 'tv' && detail.seasons.length > 1 && (
          <ScrollArea.Autosize mah={240} offsetScrollbars>
            <Stack gap="xs">
              {detail.seasons.map((season) => {
                const active = season.season_number === seasonNumber
                const suggested =
                  item.tmdb?.tmdbId === detail.id &&
                  item.tmdb.tmdbMediaType === 'tv' &&
                  item.tmdb.tmdbSeasonNumber === season.season_number
                return (
                  <Button
                    key={season.id}
                    fullWidth
                    variant={active ? 'light' : 'default'}
                    onClick={() => setSeasonOverride(season.season_number)}
                  >
                    {season.name}
                    {suggested ? '（建議）' : ''} · {season.episode_count} 集
                    {season.air_date ? ` · ${season.air_date.slice(0, 4)}` : ''}
                  </Button>
                )
              })}
            </Stack>
          </ScrollArea.Autosize>
        )}

        <Group justify="space-between">
          {!tmdb ? (
            <Button variant="light" onClick={openSearch}>
              搜尋 TMDb
            </Button>
          ) : (
            <span />
          )}
          <Group>
            <Button variant="default" onClick={() => context.closeModal(id)}>
              取消
            </Button>
            {tmdb && (
              <Button
                disabled={!chosen || listState === 'present'}
                loading={saveMutation.isPending}
                onClick={() => saveMutation.mutate()}
              >
                {listState === 'backfill' ? '補上 Bangumi ID' : '加入清單'}
              </Button>
            )}
          </Group>
        </Group>
      </Stack>
    </Modal>
  )
}
