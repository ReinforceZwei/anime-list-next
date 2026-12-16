import { useMemo, useState } from 'react'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import {
  Affix,
  Alert,
  Anchor,
  Button,
  Center,
  Collapse,
  Group,
  Loader,
  Select,
  Stack,
  Text,
  Title,
} from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { useDocumentTitle } from '@mantine/hooks'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ClientResponseError } from 'pocketbase'
import { IconAlertTriangle, IconChevronDown, IconRefresh } from '@tabler/icons-react'
import dayjs from 'dayjs'
import AppMenu from '@/components/AppMenu/AppMenu'
import { SeasonCard } from '@/components/SeasonCard/SeasonCard'
import type { TmdbPick } from '@/components/modals/TmdbSearchModal'
import { refreshSeason, setSeasonMatch } from '@/api/seasons'
import {
  seasonQueryKey,
  useRefreshCompletion,
  useSeason,
  useSeasonEntries,
  useSeasonList,
  useSeasonLive,
  useSeasonRuns,
} from '@/hooks/useSeasons'
import { useAnimeExistsMap } from '@/hooks/useAnimeExistsMap'
import { useAnimeMutation } from '@/hooks/useAnimeMutation'
import { modals } from '@/lib/modalStack'
import { showErrorNotification } from '@/lib/notifications'
import {
  canonicalCategory,
  categoryLabel,
  compareCategories,
  seasonChoices,
  seasonLabel,
  validSeasonKey,
} from '@/lib/seasonCalendar'
import { isConfidentMatch, type SeasonEntry } from '@/types/season'
import classes from './season.module.css'

export const Route = createFileRoute('/_auth/seasons/$seasonKey')({
  component: SeasonPage,
})

const outcomeLabels: Record<string, string> = {
  updated: '已更新',
  unchanged: '沒有變化',
  not_published: '尚未發布',
  failed: '失敗',
}

function formatWhen(value: string) {
  if (!value) return '尚未檢查'
  const parsed = dayjs(value)
  return parsed.isValid() ? parsed.format('YYYY-MM-DD HH:mm') : value
}

function SeasonPage() {
  const { seasonKey } = Route.useParams()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const valid = validSeasonKey(seasonKey)
  const { data: seasonList } = useSeasonList()
  const seasonQuery = useSeason(valid ? seasonKey : '')
  const entriesQuery = useSeasonEntries(seasonQuery.data?.id)
  const [refreshing, setRefreshing] = useState(false)
  const [seenRunId, setSeenRunId] = useState<string | null>(null)
  const runsQuery = useSeasonRuns(valid ? seasonKey : '')
  const [footerOpen, setFooterOpen] = useState(false)
  const [pendingId, setPendingId] = useState<string | null>(null)
  useSeasonLive()
  useDocumentTitle(seasonLabel(seasonKey, seasonQuery.data?.label))
  useRefreshCompletion(seasonKey, refreshing, seenRunId, (run) => {
    setRefreshing(false)
    queryClient.invalidateQueries({ queryKey: [...seasonQueryKey] })
    if (run.outcome === 'failed') {
      notifications.show({
        color: 'red',
        title: '同步失敗',
        message: run.error || '保留了上一份有效的新番表',
      })
    } else if (run.outcome === 'not_published') {
      notifications.show({ message: '這一季的新番表尚未發布' })
    } else if (run.outcome === 'unchanged') {
      notifications.show({ color: 'teal', message: '新番表沒有變化' })
    } else {
      notifications.show({ color: 'teal', message: '新番表已更新' })
    }
  })

  const exists = useAnimeExistsMap()
  const { createMutation } = useAnimeMutation()

  const choices = useMemo(
    () => seasonChoices(new Date(), (seasonList ?? []).map((season) => season.key)),
    [seasonList],
  )

  const refresh = useMutation({
    mutationFn: () => refreshSeason(seasonKey),
    onSuccess: (result) => {
      if (result.status === 'started') {
        setSeenRunId(runsQuery.data?.items[0]?.id ?? null)
        setRefreshing(true)
        notifications.show({ message: '開始更新這一季，完成後會重新整理卡片' })
        return
      }
      if (result.status === 'running') {
        notifications.show({ message: '已有一次同步在進行' })
        return
      }
      const seconds = result.retryAfterSeconds ?? 300
      notifications.show({
        message: `這一季剛剛更新過，請約 ${Math.max(1, Math.ceil(seconds / 60))} 分鐘後再試`,
      })
    },
    onError: showErrorNotification,
  })

  const groups = useMemo(() => {
    const main = new Map<string, SeasonEntry[]>()
    const footer: SeasonEntry[] = []
    for (const entry of entriesQuery.data ?? []) {
      if (entry.group === 'footer') footer.push(entry)
      else {
        const key = canonicalCategory(entry.category)
        const list = main.get(key) ?? []
        list.push(entry)
        main.set(key, list)
      }
    }
    const categories = [...main.keys()].sort(compareCategories)
    return { categories, main, footer }
  }, [entriesQuery.data])

  function alreadyAdded(entry: SeasonEntry) {
    if (!isConfidentMatch(entry)) return false
    return entry.tmdbMediaType === 'movie'
      ? exists('movie', entry.tmdbId)
      : exists('tv', entry.tmdbId, entry.tmdbSeasonNumber)
  }

  function addEntry(entry: SeasonEntry) {
    if (!isConfidentMatch(entry) || alreadyAdded(entry)) return
    setPendingId(entry.id)
    createMutation.mutate(
      {
        tmdbId: entry.tmdbId,
        tmdbMediaType: entry.tmdbMediaType,
        ...(entry.tmdbMediaType === 'tv'
          ? { tmdbSeasonNumber: entry.tmdbSeasonNumber }
          : {}),
      },
      {
        onSuccess: () => notifications.show({ color: 'teal', message: '已加入清單' }),
        onSettled: () => setPendingId(null),
      },
    )
  }

  function pickEntry(entry: SeasonEntry) {
    modals.openContextModal({
      modal: 'tmdbSearch',
      title: '選擇 TMDb 配對',
      innerProps: {
        mode: 'create',
        initialQuery: entry.titleJp || entry.titleCn,
        onPicked: (pick: TmdbPick) => {
          setSeasonMatch(entry.id, {
            tmdbMediaType: pick.tmdbMediaType,
            tmdbId: pick.tmdbId,
            tmdbSeasonNumber: pick.tmdbSeasonNumber ?? 0,
            matchStatus: 'manual',
          })
            .then(() => queryClient.invalidateQueries({ queryKey: [...seasonQueryKey] }))
            .catch(showErrorNotification)
        },
      },
    })
  }

  const season = seasonQuery.data
  const missingSeason =
    seasonQuery.isError &&
    seasonQuery.error instanceof ClientResponseError &&
    seasonQuery.error.status === 404
  const sourceUrl = season?.sourceUrl || `https://yuc.wiki/${seasonKey}/`
  const counts = season?.categoryCounts
    ? Object.entries(season.categoryCounts)
        .sort(([a], [b]) => compareCategories(a, b))
        .map(([name, count]) => `${categoryLabel(name)}×${count}`)
        .join('、')
    : ''

  return (
    <div className={classes.page}>
      <Affix position={{ top: 10, left: 10 }}>
        <AppMenu />
      </Affix>
      <header className={classes.header}>
        <Stack gap="xs">
          <Group justify="space-between" align="flex-end" wrap="wrap">
            <Title order={2}>{seasonLabel(seasonKey, season?.label)}</Title>
            <Group gap="xs">
              <Select
                aria-label="切換季度"
                data={choices.map((key) => ({
                  value: key,
                  label: seasonLabel(
                    key,
                    seasonList?.find((item) => item.key === key)?.label,
                  ),
                }))}
                value={valid ? seasonKey : null}
                onChange={(value) => {
                  if (value) {
                    navigate({
                      to: '/seasons/$seasonKey',
                      params: { seasonKey: value },
                    })
                  }
                }}
                w={240}
                allowDeselect={false}
              />
              <Button
                variant="light"
                leftSection={<IconRefresh size={16} />}
                loading={refresh.isPending || refreshing}
                disabled={!valid}
                onClick={() => refresh.mutate()}
              >
                更新
              </Button>
            </Group>
          </Group>
          {valid && season && (
            <Text size="sm" c="dimmed">
              來源：
              <Anchor href={sourceUrl} target="_blank" rel="noreferrer">
                長門番堂
              </Anchor>
              {season.declaredCount > 0 && `，共 ${season.declaredCount} 部`}
              {counts && `（${counts}）`}
              {season.footerCount > 0 && `，頁尾另有 ${season.footerCount} 部`}
              。上次更新 {formatWhen(season.lastChangedAt)}，上次檢查{' '}
              {formatWhen(season.lastCheckedAt)}
              {season.needsReviewCount > 0 &&
                `，${season.needsReviewCount} 部需要確認配對`}
              。
            </Text>
          )}
          {!valid && (
            <Alert color="red" icon={<IconAlertTriangle size={16} />}>
              季度編號需為一月、四月、七月或十月，例如 202701。
            </Alert>
          )}
          {season?.status === 'failed' && (
            <Alert color="red" icon={<IconAlertTriangle size={16} />} title="最近一次更新失敗">
              {season.lastError || '保留了上一份有效的新番表。'}
            </Alert>
          )}
          {season?.status === 'not_published' && (
            <Alert color="yellow">這一季的新番表尚未在長門番堂發布。</Alert>
          )}
          {missingSeason && (
            <Alert color="blue">
              這一季還沒有同步過。按「更新」從長門番堂抓取。
            </Alert>
          )}
        </Stack>
      </header>

      {seasonQuery.isLoading || entriesQuery.isLoading ? (
        <Center mih={240}>
          <Loader />
        </Center>
      ) : (
        <>
          {groups.categories.map((category) => (
            <section key={category}>
              <Title className={classes.section} order={3}>
                {categoryLabel(category) || '未分類'}
              </Title>
              <div className={classes.grid}>
                {groups.main.get(category)?.map((entry) => (
                  <SeasonCard
                    key={entry.id}
                    entry={entry}
                    added={alreadyAdded(entry)}
                    pending={pendingId === entry.id && createMutation.isPending}
                    onAdd={addEntry}
                    onPick={pickEntry}
                  />
                ))}
              </div>
            </section>
          ))}
          {groups.footer.length > 0 && (
            <div className={classes.footerBlock}>
              <Button
                variant="subtle"
                color="gray"
                rightSection={<IconChevronDown size={16} />}
                onClick={() => setFooterOpen((open) => !open)}
              >
                頁尾未詳細介紹的 {groups.footer.length} 部
              </Button>
              <Collapse expanded={footerOpen}>
                <div className={classes.grid}>
                  {groups.footer.map((entry) => (
                    <SeasonCard
                      key={entry.id}
                      entry={entry}
                      added={alreadyAdded(entry)}
                      pending={pendingId === entry.id && createMutation.isPending}
                      onAdd={addEntry}
                      onPick={pickEntry}
                    />
                  ))}
                </div>
              </Collapse>
            </div>
          )}
        </>
      )}

      {(runsQuery.data?.items.length ?? 0) > 0 && (
        <Stack className={classes.runs} gap={4}>
          <Text size="sm" fw={600}>
            最近的同步
          </Text>
          {runsQuery.data?.items.map((run) => (
            <Text key={run.id} size="xs" c="dimmed">
              {formatWhen(run.finishedAt || run.startedAt)} ·{' '}
              {run.trigger === 'manual' ? '手動' : '排程'} ·{' '}
              {outcomeLabels[run.outcome] || run.outcome}
              {run.error ? ` · ${run.error}` : ''}
            </Text>
          ))}
        </Stack>
      )}

      <Text className={classes.credit} size="xs" c="dimmed">
        新番表來自
        <Anchor href="https://yuc.wiki/" target="_blank" rel="noreferrer">
          長門番堂
        </Anchor>
        （長門有C），授權 CC BY-NC-SA 4.0。簡介來自
        <Anchor href="https://bgm.tv/" target="_blank" rel="noreferrer">
          Bangumi
        </Anchor>
        。配對使用
        <Anchor href="https://www.themoviedb.org/" target="_blank" rel="noreferrer">
          TMDb
        </Anchor>
        。
      </Text>
    </div>
  )
}
