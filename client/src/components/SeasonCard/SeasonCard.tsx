import { Anchor, Badge, Button, Paper, Text } from '@mantine/core'
import { IconCheck, IconPlus, IconSearch } from '@tabler/icons-react'
import { pb } from '@/lib/pb'
import { categoryLabel, footerKindLabel } from '@/lib/seasonCalendar'
import { isConfidentMatch, type SeasonEntry } from '@/types/season'
import classes from './SeasonCard.module.css'

const changeLabels: Record<string, { label: string; color: string }> = {
  new: { label: '新', color: 'teal' },
  changed: { label: '有變動', color: 'yellow' },
  missing: { label: '已下架', color: 'gray' },
}

function linkText(label: string) {
  if (label.includes('官网') || label.includes('官網')) return '官網'
  return label
}

export function SeasonCard({
  entry,
  added,
  pending,
  onAdd,
  onPick,
}: {
  entry: SeasonEntry
  added: boolean
  pending: boolean
  onAdd: (entry: SeasonEntry) => void
  onPick: (entry: SeasonEntry) => void
}) {
  const cover = entry.cover
    ? pb.files.getURL(entry, entry.cover, { thumb: '300x0' })
    : ''
  const change = changeLabels[entry.changeKind]
  const confident = isConfidentMatch(entry)
  const missing = entry.state === 'missing'
  const needsReview =
    !missing &&
    entry.group !== 'footer' &&
    (entry.matchStatus === 'none' ||
      entry.matchStatus === 'rejected' ||
      entry.matchStatus === '')
  const broadcast = [entry.broadcast, entry.broadcastExtra].filter(Boolean).join(' ')
  const meta = [
    entry.group === 'footer' ? footerKindLabel(entry.footerKind) : categoryLabel(entry.category),
    entry.tags,
  ]
    .filter(Boolean)
    .join('　')
  const links = (entry.links ?? []).filter((link) => link.url).slice(0, 3)

  return (
    <Paper
      radius="md"
      withBorder
      className={missing ? `${classes.card} ${classes.missing}` : classes.card}
    >
      <div className={classes.coverWrap}>
        {cover ? (
          <img className={classes.cover} src={cover} alt="" loading="lazy" />
        ) : (
          <div className={classes.placeholder}>沒有封面</div>
        )}
        <div className={classes.badges}>
          {entry.marker && (
            <Badge size="xs" variant="filled" color="dark">
              {entry.marker}
            </Badge>
          )}
          {change && (
            <Badge size="xs" variant="filled" color={change.color}>
              {change.label}
            </Badge>
          )}
          {needsReview && (
            <Badge size="xs" variant="filled" color="orange">
              需確認
            </Badge>
          )}
        </div>
      </div>
      <div className={classes.body}>
        <Text className={classes.title} fw={600} lineClamp={2}>
          {entry.titleCn || entry.titleJp}
        </Text>
        {entry.titleJp && entry.titleJp !== entry.titleCn && (
          <Text className={classes.jp} lineClamp={2}>
            {entry.titleJp}
          </Text>
        )}
        {meta && <p className={classes.meta}>{meta}</p>}
        {broadcast && <p className={classes.meta}>放送：{broadcast}</p>}
        {entry.synopsis && <p className={classes.synopsis}>{entry.synopsis}</p>}
        {(entry.bgmId > 0 || links.length > 0) && (
          <p className={classes.links}>
            {entry.bgmId > 0 && (
              <Anchor
                href={`https://bgm.tv/subject/${entry.bgmId}`}
                target="_blank"
                rel="noreferrer"
                size="xs"
              >
                Bangumi
              </Anchor>
            )}
            {links.map((link) => (
              <Anchor
                key={link.url}
                href={link.url}
                target="_blank"
                rel="noreferrer"
                size="xs"
              >
                {linkText(link.label)}
              </Anchor>
            ))}
          </p>
        )}
        <div className={classes.actions}>
          {missing ? null : added ? (
            <Badge variant="light" color="teal" leftSection={<IconCheck size={12} />}>
              已加入
            </Badge>
          ) : confident ? (
            <Button
              size="xs"
              variant="light"
              leftSection={<IconPlus size={14} />}
              loading={pending}
              onClick={() => onAdd(entry)}
            >
              加入清單
            </Button>
          ) : (
            <Button
              size="xs"
              variant="default"
              leftSection={<IconSearch size={14} />}
              loading={pending}
              onClick={() => onPick(entry)}
            >
              選擇配對
            </Button>
          )}
        </div>
      </div>
    </Paper>
  )
}
