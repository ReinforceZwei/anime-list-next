import { useEffect, useMemo, useRef, useState } from 'react'
import dayjs from 'dayjs'
import {
  ActionIcon,
  Badge,
  Box,
  Button,
  Center,
  Divider,
  Group,
  Image,
  Loader,
  Modal,
  ScrollArea,
  Spoiler,
  Stack,
  Text,
  TextInput,
  ThemeIcon,
  UnstyledButton,
  useMantineTheme,
} from '@mantine/core'
import { useDebouncedValue, useMediaQuery } from '@mantine/hooks'
import { modals as mantineModals } from '@/lib/modalStack'
import {
  IconArrowLeft,
  IconCheck,
  IconExternalLink,
  IconHelp,
  IconLink,
  IconPlus,
  IconSearch,
  IconX,
} from '@tabler/icons-react'
import type { ContextModalProps } from '@/lib/modalStack'
import { useTmdbSearch, useTmdbDetail } from '@/hooks/useTmdb'
import { useAnimeExistsMap } from '@/hooks/useAnimeExistsMap'
import { useAnimeMutation } from '@/hooks/useAnimeMutation'
import { useAnimeList } from '@/hooks/useAnimeList'
import type { TmdbSearchItem } from '@/types/tmdb'

export type TmdbPick = {
  tmdbId: number
  tmdbMediaType: 'tv' | 'movie'
  tmdbSeasonNumber?: number
}

type TmdbSearchInnerProps =
  | {
      mode?: 'create'
      initialQuery?: string
      onSaved?: (id: string) => void
      onPicked?: (pick: TmdbPick) => void
    }
  | {
      mode: 'link'
      animeId: string
      initialQuery?: string
      onSaved?: (id: string) => void
    }

function ExistsBadge() {
  return (
    <Group gap={4} align="center">
      <ThemeIcon size="xs" radius="xl" color="teal" variant="light">
        <IconCheck size="1em" />
      </ThemeIcon>
      <Text size="xs" c="teal" fw={500}>
        已加入
      </Text>
    </Group>
  )
}

export function TmdbSearchModal({
  context,
  innerProps,
  title,
  modalProps,
}: ContextModalProps<TmdbSearchInnerProps>) {
  const mode = innerProps.mode ?? 'create'
  const linkProps =
    mode === 'link'
      ? (innerProps as { mode: 'link'; animeId: string; initialQuery?: string })
      : null
  const animeId = linkProps?.animeId ?? null
  const onSaved = innerProps.onSaved
  const onPicked = 'onPicked' in innerProps ? innerProps.onPicked : undefined

  const [query, setQuery] = useState(innerProps.initialQuery ?? '')
  const [debounced] = useDebouncedValue(query, 400)
  const [selected, setSelected] = useState<TmdbSearchItem | null>(null)
  const [mobileView, setMobileView] = useState<'search' | 'detail'>('search')
  const inputRef = useRef<HTMLInputElement>(null)

  const isMobile = useMediaQuery('(max-width: 780px)')
  const theme = useMantineTheme()
  const colors = useMemo(
    () =>
      theme.variantColorResolver({
        color: theme.primaryColor,
        theme,
        variant: 'light',
      }),
    [theme],
  )

  const exists = useAnimeExistsMap()
  const { createMutation, updateMutation } = useAnimeMutation()
  const { data: animeList } = useAnimeList()
  const targetAnime = useMemo(
    () => (animeId ? animeList?.find((a) => a.id === animeId) : undefined),
    [animeList, animeId],
  )

  const { data: results, isFetching } = useTmdbSearch(debounced)
  const activeSelected = selected ?? results?.[0] ?? null
  const { data: detail, isFetching: detailFetching } = useTmdbDetail(
    activeSelected?.mediaType ?? null,
    activeSelected?.id ?? null,
  )

  const movieExists = useMemo(
    () => (detail?.mediaType === 'movie' ? exists('movie', detail.id) : false),
    [detail, exists],
  )

  const seasonExistsMap = useMemo(() => {
    if (detail?.mediaType !== 'tv' || !detail.seasons)
      return new Map<number, boolean>()
    return new Map(
      detail.seasons.map((s) => [
        s.season_number,
        exists('tv', detail.id, s.season_number),
      ]),
    )
  }, [detail, exists])

  function handleQueryChange(nextQuery: string) {
    setQuery(nextQuery)
    setSelected(null)
    setMobileView('search')
  }

  function handleSelect(item: TmdbSearchItem) {
    setSelected(item)
    if (isMobile) setMobileView('detail')
  }

  useEffect(() => {
    setTimeout(() => {
      inputRef.current?.focus()
    }, 100)
  }, [])

  function handleCreate(
    tmdbId: number,
    tmdbMediaType: 'tv' | 'movie',
    tmdbSeasonNumber?: number,
  ) {
    onPicked?.({ tmdbId, tmdbMediaType, tmdbSeasonNumber })
    const already =
      tmdbMediaType === 'movie'
        ? exists('movie', tmdbId)
        : exists('tv', tmdbId, tmdbSeasonNumber)
    if (already) {
      if (onPicked) context.closeAll()
      return
    }
    createMutation.mutate(
      { tmdbId, tmdbMediaType, tmdbSeasonNumber },
      {
        onSuccess: (record) => {
          onSaved?.(record.id)
          if (onPicked) context.closeAll()
        },
      },
    )
  }

  function handleLink(
    tmdbId: number,
    tmdbMediaType: 'tv' | 'movie',
    tmdbSeasonNumber?: number,
  ) {
    if (!targetAnime) return
    updateMutation.mutate(
      { ...targetAnime, tmdbId, tmdbMediaType, tmdbSeasonNumber },
      { onSuccess: () => context.closeAll() },
    )
  }

  // ── "Not my season" custom season creation ─────────────────────────────

  function openCustomSeasonModal() {
    if (!detail || detail.mediaType !== 'tv') return
    mantineModals.openContextModal({
      modal: 'customSeason',
      title: '建立自訂季度',
      innerProps: {
        detail: { id: detail.id, name: detail.name, seasons: detail.seasons },
        onSaved,
      },
    })
  }

  // ── Shared panels ────────────────────────────────────────────────────────

  const searchPanel = (
    <Stack
      h="100%"
      gap="xs"
      w={isMobile ? '100%' : 280}
      pr={isMobile ? 0 : 'md'}
      style={
        isMobile
          ? { minHeight: 0 }
          : {
              minHeight: 0,
              flexShrink: 0,
              borderRight: '1px solid var(--mantine-color-default-border)',
            }
      }
    >
      <TextInput
        placeholder="搜尋電影與電視劇…"
        leftSection={<IconSearch size="1em" />}
        rightSection={
          isFetching ? (
            <Loader size="xs" />
          ) : query ? (
            <ActionIcon
              variant="subtle"
              color="gray"
              size="sm"
              onClick={() => {
                handleQueryChange('')
                inputRef.current?.focus()
              }}
            >
              <IconX size="1em" />
            </ActionIcon>
          ) : null
        }
        value={query}
        onChange={(e) => handleQueryChange(e.currentTarget.value)}
        size="sm"
        ref={inputRef}
      />

      <ScrollArea flex={1} offsetScrollbars>
        {results?.length === 0 && (
          <Center py="lg">
            <Text size="sm" c="dimmed">
              沒有結果
            </Text>
          </Center>
        )}
        <Stack gap={2}>
          {results?.map((item) => (
            <UnstyledButton
              key={item.id}
              onClick={() => handleSelect(item)}
              p="xs"
              style={(theme) => ({
                borderRadius: theme.radius.sm,
                backgroundColor:
                  activeSelected?.id === item.id
                    ? colors.background
                    : 'transparent',
              })}
            >
              <Group
                justify="space-between"
                align="flex-start"
                wrap="nowrap"
                gap="xs"
              >
                <Stack gap={2} style={{ flex: 1, minWidth: 0 }}>
                  <Text size="sm" fw={500} lineClamp={1}>
                    {item.title}
                  </Text>
                  {item.originalTitle && item.originalTitle !== item.title && (
                    <Text size="xs" c="dimmed" lineClamp={1}>
                      {item.originalTitle}
                    </Text>
                  )}
                </Stack>
                <Stack gap={4} align="flex-end" style={{ flexShrink: 0 }}>
                  <Badge
                    size="xs"
                    variant="light"
                    color={item.mediaType === 'tv' ? 'blue' : 'grape'}
                  >
                    {item.mediaType === 'tv' ? '電視劇' : '電影'}
                  </Badge>
                  {item.year && (
                    <Text size="xs" c="dimmed">
                      {item.year}
                    </Text>
                  )}
                </Stack>
              </Group>
            </UnstyledButton>
          ))}
        </Stack>
      </ScrollArea>

      {mode === 'create' && (
        <Button
          variant="subtle"
          size="xs"
          color="dimmed"
          onClick={() =>
            mantineModals.openContextModal({
              modal: 'addAnime',
              title: '手動新增',
              innerProps: { onSaved },
            })
          }
        >
          手動新增
        </Button>
      )}
    </Stack>
  )

  const detailPanel = (
    <Box
      flex={1}
      h="100%"
      pl={isMobile ? 0 : 'md'}
      style={{ minWidth: 0, minHeight: 0 }}
    >
      {!activeSelected ? (
        <Center h="100%">
          <Text size="sm" c="dimmed">
            搜尋並選擇作品
          </Text>
        </Center>
      ) : detailFetching ? (
        <Center h="100%">
          <Loader />
        </Center>
      ) : detail ? (
        <ScrollArea h="100%" offsetScrollbars>
          {isMobile && (
            <ActionIcon
              variant="subtle"
              mb="xs"
              onClick={() => setMobileView('search')}
            >
              <IconArrowLeft size="1em" />
            </ActionIcon>
          )}

          <Group align="flex-start" gap="md" wrap="nowrap">
            <Image
              src={detail.poster_path || undefined}
              fallbackSrc="https://placehold.co/100x150?text=?"
              w={140}
              radius="sm"
              style={{
                flexShrink: 0,
                cursor: detail.posterOriginal ? 'pointer' : undefined,
              }}
              onClick={
                detail.posterOriginal
                  ? () => {
                      const posterModalId = mantineModals.open({
                        size: 'auto',
                        padding: 0,
                        withCloseButton: false,
                        children: (
                          <Image
                            src={detail.posterOriginal}
                            alt={
                              detail.mediaType === 'tv'
                                ? detail.name
                                : detail.title
                            }
                            fit="contain"
                            mah="90vh"
                            style={{ display: 'block' }}
                            onClick={() => mantineModals.close(posterModalId)}
                          />
                        ),
                      })
                    }
                  : undefined
              }
            />
            <Stack gap="xs" style={{ flex: 1, minWidth: 0 }}>
              <Text fw={700} size="lg" lh={1.2}>
                {detail.mediaType === 'tv' ? detail.name : detail.title}
              </Text>
              {(() => {
                const origTitle =
                  detail.mediaType === 'tv'
                    ? detail.original_name
                    : detail.original_title
                const dispTitle =
                  detail.mediaType === 'tv' ? detail.name : detail.title
                return origTitle && origTitle !== dispTitle ? (
                  <Text size="sm" c="dimmed">
                    {origTitle}
                  </Text>
                ) : null
              })()}
              <Group gap="xs">
                <Badge
                  variant="light"
                  color={detail.mediaType === 'tv' ? 'blue' : 'grape'}
                >
                  {detail.mediaType === 'tv' ? '電視劇' : '電影'}
                </Badge>
                {(() => {
                  const date =
                    detail.mediaType === 'tv'
                      ? detail.first_air_date
                      : detail.release_date
                  return date ? (
                    <Text size="sm" c="dimmed">
                      {dayjs(date).format('YYYY')}
                    </Text>
                  ) : null
                })()}
              </Group>
              {detail.overview && (
                <Spoiler
                  maxHeight={60}
                  showLabel="顯示更多"
                  hideLabel="顯示較少"
                >
                  <Text size="sm" c="dimmed">
                    {detail.overview}
                  </Text>
                </Spoiler>
              )}
              <Button
                variant="subtle"
                size="xs"
                color="dimmed"
                leftSection={<IconExternalLink size="1em" />}
                w="fit-content"
                onClick={() => {
                  mantineModals.openContextModal({
                    modal: 'tmdbMetadata',
                    title: 'TMDb 詳細資料',
                    innerProps: {
                      tmdbId: detail.id,
                      tmdbMediaType: detail.mediaType,
                      title:
                        detail.mediaType === 'tv' ? detail.name : detail.title,
                    },
                  })
                }}
              >
                TMDb 詳細資料
              </Button>
              {detail.mediaType === 'movie' &&
                (mode === 'link' ? (
                  <Button
                    size="xs"
                    variant="light"
                    leftSection={<IconLink size="1em" />}
                    mt={4}
                    w="fit-content"
                    loading={updateMutation.isPending}
                    disabled={!targetAnime}
                    onClick={() => handleLink(detail.id, 'movie')}
                  >
                    連結
                  </Button>
                ) : movieExists && onPicked ? (
                  <Button
                    size="xs"
                    variant="light"
                    mt={4}
                    w="fit-content"
                    onClick={() => handleCreate(detail.id, 'movie')}
                  >
                    使用此配對
                  </Button>
                ) : movieExists ? (
                  <ExistsBadge />
                ) : (
                  <Button
                    size="xs"
                    variant="light"
                    leftSection={<IconPlus size="1em" />}
                    mt={4}
                    w="fit-content"
                    loading={createMutation.isPending}
                    onClick={() => handleCreate(detail.id, 'movie')}
                  >
                    建立紀錄
                  </Button>
                ))}
            </Stack>
          </Group>

          {detail.mediaType === 'tv' && detail.seasons && (
            <>
              <Divider my="md" label="分季" labelPosition="left" />
              <Stack gap="xs">
                {detail.seasons.map((season) => (
                  <Group
                    key={season.season_number}
                    justify="space-between"
                    wrap="nowrap"
                    px="sm"
                    py="xs"
                    style={{
                      borderRadius: 'var(--mantine-radius-sm)',
                      border: '1px solid var(--mantine-color-default-border)',
                    }}
                  >
                    <Text size="sm" fw={500} lineClamp={1} style={{ flex: 1 }}>
                      {season.name}
                    </Text>
                    <Group gap="xs" style={{ flexShrink: 0 }}>
                      <Badge size="xs" variant="outline">
                        {season.episode_count} 集
                      </Badge>
                      {season.air_date && (
                        <Text size="xs" c="dimmed">
                          {season.air_date.slice(0, 4)}
                        </Text>
                      )}
                      {mode === 'link' ? (
                        <Button
                          size="xs"
                          variant="light"
                          leftSection={<IconLink size="1em" />}
                          loading={
                            updateMutation.isPending &&
                            updateMutation.variables?.tmdbSeasonNumber ===
                              season.season_number
                          }
                          disabled={updateMutation.isPending || !targetAnime}
                          onClick={() =>
                            handleLink(detail.id, 'tv', season.season_number)
                          }
                        >
                          連結
                        </Button>
                      ) : seasonExistsMap.get(season.season_number) && onPicked ? (
                        <Button
                          size="xs"
                          variant="light"
                          onClick={() =>
                            handleCreate(detail.id, 'tv', season.season_number)
                          }
                        >
                          使用此配對
                        </Button>
                      ) : seasonExistsMap.get(season.season_number) ? (
                        <ExistsBadge />
                      ) : (
                        <Button
                          size="xs"
                          variant="light"
                          leftSection={<IconPlus size="1em" />}
                          loading={
                            createMutation.isPending &&
                            createMutation.variables?.tmdbSeasonNumber ===
                              season.season_number
                          }
                          disabled={createMutation.isPending}
                          onClick={() =>
                            handleCreate(detail.id, 'tv', season.season_number)
                          }
                        >
                          加入
                        </Button>
                      )}
                    </Group>
                  </Group>
                ))}
              </Stack>

              {mode === 'create' && (
                <>
                  <Divider my="xs" />
                  <Button
                    variant="subtle"
                    size="xs"
                    color="dimmed"
                    leftSection={<IconHelp size="1em" />}
                    onClick={openCustomSeasonModal}
                    fullWidth
                  >
                    沒有我要的季度
                  </Button>
                </>
              )}
            </>
          )}
        </ScrollArea>
      ) : null}
    </Box>
  )

  // ── Layout: stack on mobile, side-by-side on desktop ─────────────────────

  const content = isMobile ? (
    <Box flex={1} h="100%" style={{ minHeight: 0 }}>
      {mobileView === 'search' ? searchPanel : detailPanel}
    </Box>
  ) : (
    <Group
      align="stretch"
      gap={0}
      flex={1}
      h="100%"
      wrap="nowrap"
      style={{ minHeight: 0 }}
    >
      {searchPanel}
      {detailPanel}
    </Group>
  )

  return (
    <Modal
      title={title}
      size="xl"
      {...modalProps}
      styles={{
        content: {
          height: 'min(590px, calc(100dvh - var(--modal-y-offset, 5dvh) * 2))',
          display: 'flex',
          flexDirection: 'column',
        },
        body: {
          flex: 1,
          minHeight: 0,
          display: 'flex',
          flexDirection: 'column',
        },
      }}
    >
      {content}
    </Modal>
  )
}
