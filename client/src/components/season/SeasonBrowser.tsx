import { useEffect, useMemo, useState } from 'react'
import {
  ActionIcon,
  Affix,
  Badge,
  Button,
  Card,
  Center,
  Container,
  Group,
  Image,
  Loader,
  Paper,
  SegmentedControl,
  Select,
  SimpleGrid,
  Stack,
  Text,
  Title,
} from '@mantine/core'
import { useDocumentTitle } from '@mantine/hooks'
import { notifications } from '@mantine/notifications'
import {
  IconAlertTriangle,
  IconArrowLeft,
  IconSortAscending,
  IconSortDescending,
} from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import AppMenu from '@/components/AppMenu/AppMenu'
import glass from '@/components/Glass.module.css'
import { modals } from '@/lib/modalStack'
import {
  groupSeasonItems,
  seasonItemTitle,
  seasonListState,
  sortSeasonLabels,
} from '@/lib/seasonBrowser'
import { useAnimeList } from '@/hooks/useAnimeList'
import { useSeasonAnime } from '@/hooks/useSeasonAnime'
import { useUserPreferences } from '@/hooks/useUserPreferences'
import { useUserPreferencesMutation } from '@/hooks/useUserPreferencesMutation'
import {
  DEFAULT_SEASON_BROWSER,
  DEFAULT_UI_CONFIG,
  type SeasonBrowserConfig,
} from '@/types/anime'
import type { SeasonAnimeItem } from '@/types/season'

export function SeasonBrowser() {
  const navigate = useNavigate()
  const { data: prefs, isSuccess: prefsReady } = useUserPreferences()
  const { saveMutation } = useUserPreferencesMutation()
  const { data: animeList } = useAnimeList()
  const [season, setSeason] = useState<string | undefined>(undefined)
  const { data, isLoading, isError, error, isFetching } = useSeasonAnime(season)

  const browser: SeasonBrowserConfig = {
    ...DEFAULT_SEASON_BROWSER,
    ...prefs?.uiConfig?.seasonBrowser,
  }

  useDocumentTitle(data?.season ? `${data.season} 新番` : '季度新番')

  useEffect(() => {
    if (!data?.stale) return
    notifications.show({
      message: 'AniBT 暫時無法連線，顯示的是稍早的季度資料',
      color: 'yellow',
    })
  }, [data?.season, data?.stale])

  const groups = useMemo(
    () =>
      groupSeasonItems(
        data?.items ?? [],
        browser.groupBy,
        browser.sortBy,
        browser.sortOrder,
      ),
    [data?.items, browser.groupBy, browser.sortBy, browser.sortOrder],
  )

  const seasonOptions = useMemo(() => {
    const labels = [...(data?.availableSeasons ?? [])]
    for (const extra of [data?.currentSeason, data?.season]) {
      if (extra && !labels.includes(extra)) labels.push(extra)
    }
    return sortSeasonLabels(labels).map((label) => ({ value: label, label }))
  }, [data?.availableSeasons, data?.currentSeason, data?.season])

  function updateBrowser(patch: Partial<SeasonBrowserConfig>) {
    if (!prefsReady) return
    const next = { ...browser, ...patch }
    saveMutation.mutate({
      id: prefs?.id,
      uiConfig: {
        ...DEFAULT_UI_CONFIG,
        ...prefs?.uiConfig,
        seasonBrowser: next,
      },
      attachSeasonTag: prefs?.attachSeasonTag !== false,
    })
  }

  function openPreview(item: SeasonAnimeItem) {
    modals.openContextModal({
      modal: 'seasonPreview',
      title: seasonItemTitle(item),
      innerProps: { item, seasonLabel: data?.season ?? '' },
    })
  }

  return (
    <div>
      <Affix position={{ top: 10, left: 10 }}>
        <AppMenu />
      </Affix>
      <Container size="lg" pt={64} pb="xl">
        <Stack gap="md">
          <Group justify="space-between" align="flex-end" wrap="wrap">
            <Group gap="sm">
              <ActionIcon
                variant="white"
                size="lg"
                radius="xl"
                className={glass.roundButton}
                aria-label="返回清單"
                onClick={() => navigate({ to: '/' })}
              >
                <IconArrowLeft size="1.2em" />
              </ActionIcon>
              <div>
                <Title order={2}>季度新番</Title>
                <Text size="sm" c="dimmed">
                  資料來自 AniBT
                  {data?.currentSeason ? ` · 現在是 ${data.currentSeason}` : ''}
                </Text>
              </div>
            </Group>
            <Select
              aria-label="季度"
              placeholder="季度"
              data={seasonOptions}
              value={season ?? data?.season ?? null}
              onChange={(value) => value && setSeason(value)}
              allowDeselect={false}
              w={140}
              rightSection={isFetching ? <Loader size="xs" /> : undefined}
            />
          </Group>

          <Group gap="sm" wrap="wrap">
            <SegmentedControl
              value={browser.view}
              disabled={!prefsReady}
              onChange={(value) =>
                updateBrowser({ view: value as SeasonBrowserConfig['view'] })
              }
              data={[
                { value: 'grid', label: '海報' },
                { value: 'list', label: '列表' },
              ]}
            />
            <SegmentedControl
              value={browser.groupBy}
              disabled={!prefsReady}
              onChange={(value) =>
                updateBrowser({
                  groupBy: value as SeasonBrowserConfig['groupBy'],
                })
              }
              data={[
                { value: 'weekday', label: '依星期' },
                { value: 'none', label: '全部' },
              ]}
            />
            <Select
              aria-label="排序"
              disabled={!prefsReady}
              value={browser.sortBy}
              onChange={(value) =>
                value &&
                updateBrowser({
                  sortBy: value as SeasonBrowserConfig['sortBy'],
                })
              }
              allowDeselect={false}
              w={140}
              data={[
                { value: 'premiereDate', label: '首播日期' },
                { value: 'rating', label: '評分' },
                { value: 'title', label: '標題' },
              ]}
            />
            <ActionIcon
              variant="default"
              size="lg"
              disabled={!prefsReady}
              aria-label={browser.sortOrder === 'asc' ? '改為由大到小' : '改為由小到大'}
              onClick={() =>
                updateBrowser({
                  sortOrder: browser.sortOrder === 'asc' ? 'desc' : 'asc',
                })
              }
            >
              {browser.sortOrder === 'asc' ? (
                <IconSortAscending size="1.1em" />
              ) : (
                <IconSortDescending size="1.1em" />
              )}
            </ActionIcon>
          </Group>

          {isLoading && (
            <Center py="xl">
              <Loader />
            </Center>
          )}

          {isError && (
            <Paper p="xl" radius="md" withBorder>
              <Stack align="center" gap="sm">
                <IconAlertTriangle />
                <Text fw={600}>無法載入季度資料</Text>
                <Text size="sm" c="dimmed">
                  {error instanceof Error ? error.message : '請稍後再試'}
                </Text>
              </Stack>
            </Paper>
          )}

          {!isLoading && !isError && (data?.items.length ?? 0) === 0 && (
            <Paper p="xl" radius="md" withBorder>
              <Text ta="center" c="dimmed">
                {data?.season ?? '這個季度'}還沒有資料
              </Text>
            </Paper>
          )}

          {groups.map((group) => (
            <Stack key={group.key} gap="sm">
              {group.label && (
                <Text fw={700}>
                  {group.label}
                  <Text span c="dimmed" fw={400} ml={8}>
                    {group.items.length}
                  </Text>
                </Text>
              )}
              {browser.view === 'grid' ? (
                <SimpleGrid cols={{ base: 2, xs: 3, sm: 4, md: 5 }} spacing="sm">
                  {group.items.map((item) => (
                    <SeasonCard
                      key={item.bgmId}
                      item={item}
                      state={seasonListState(animeList ?? [], item)}
                      onAdd={() => openPreview(item)}
                    />
                  ))}
                </SimpleGrid>
              ) : (
                <Stack gap="xs">
                  {group.items.map((item) => (
                    <SeasonRow
                      key={item.bgmId}
                      item={item}
                      state={seasonListState(animeList ?? [], item)}
                      onAdd={() => openPreview(item)}
                    />
                  ))}
                </Stack>
              )}
            </Stack>
          ))}
        </Stack>
      </Container>
    </div>
  )
}

function SeasonCard({
  item,
  state,
  onAdd,
}: {
  item: SeasonAnimeItem
  state: ReturnType<typeof seasonListState>
  onAdd: () => void
}) {
  return (
    <Card
      padding="xs"
      radius="md"
      withBorder
      h="100%"
      style={{ display: 'flex', flexDirection: 'column' }}
    >
      <Card.Section>
        <Image
          src={item.cover || undefined}
          fallbackSrc="https://placehold.co/300x420?text=?"
          h={210}
          fit="cover"
          alt=""
        />
      </Card.Section>
      <Text fw={600} size="sm" lineClamp={2} mt="xs" mih="2.6em">
        {seasonItemTitle(item)}
      </Text>
      <Group gap={6} mt={4}>
        {item.kind && (
          <Badge size="xs" variant="light">
            {item.kind}
          </Badge>
        )}
        {item.episodes > 0 && (
          <Text size="xs" c="dimmed">
            {item.episodes} 集
          </Text>
        )}
        {item.rating > 0 && (
          <Text size="xs" c="dimmed">
            {item.rating.toFixed(1)}
          </Text>
        )}
      </Group>
      <Text size="xs" c="dimmed" mt={4} mih="1.2em">
        {!item.tmdb && state === 'absent' ? '尚未對應 TMDb' : '\u00a0'}
      </Text>
      <div style={{ marginTop: 'auto', paddingTop: 'var(--mantine-spacing-xs)' }}>
        <AddButton state={state} onAdd={onAdd} block />
      </div>
    </Card>
  )
}

function SeasonRow({
  item,
  state,
  onAdd,
}: {
  item: SeasonAnimeItem
  state: ReturnType<typeof seasonListState>
  onAdd: () => void
}) {
  return (
    <Paper p="xs" radius="md" withBorder>
      <Group wrap="nowrap" align="center">
        <Image
          src={item.cover || undefined}
          fallbackSrc="https://placehold.co/60x90?text=?"
          w={48}
          h={72}
          radius="sm"
          fit="cover"
          alt=""
        />
        <div style={{ flex: 1, minWidth: 0 }}>
          <Text fw={600} size="sm" lineClamp={1}>
            {seasonItemTitle(item)}
          </Text>
          <Text size="xs" c="dimmed">
            {[
              item.premiereDate,
              item.episodes > 0 ? `${item.episodes} 集` : '',
              item.rating > 0 ? item.rating.toFixed(1) : '',
              item.tmdb ? '' : '尚未對應 TMDb',
            ]
              .filter(Boolean)
              .join(' · ')}
          </Text>
        </div>
        <AddButton state={state} onAdd={onAdd} />
      </Group>
    </Paper>
  )
}

function AddButton({
  state,
  onAdd,
  block = false,
}: {
  state: ReturnType<typeof seasonListState>
  onAdd: () => void
  block?: boolean
}) {
  const label =
    state === 'present' ? '已加入' : state === 'backfill' ? '補上編號' : '加入'
  return (
    <Button
      mt={0}
      size="xs"
      variant="light"
      color={state === 'present' ? 'teal' : undefined}
      disabled={state === 'present'}
      onClick={state === 'present' ? undefined : onAdd}
      fullWidth={block}
      style={block ? undefined : { flexShrink: 0 }}
    >
      {label}
    </Button>
  )
}
