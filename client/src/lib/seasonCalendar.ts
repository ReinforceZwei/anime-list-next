export interface SeasonQuarter {
  year: number
  month: number
}

const HKT_OFFSET_MS = 8 * 60 * 60 * 1000
const DAY_MS = 24 * 60 * 60 * 1000

const seasonNames: Record<number, string> = {
  1: '冬季',
  4: '春季',
  7: '夏季',
  10: '秋季',
}

function hktParts(now: Date) {
  const shifted = new Date(now.getTime() + HKT_OFFSET_MS)
  return {
    year: shifted.getUTCFullYear(),
    month: shifted.getUTCMonth() + 1,
    day: shifted.getUTCDate(),
  }
}

export function seasonKey(season: SeasonQuarter) {
  return `${season.year}${String(season.month).padStart(2, '0')}`
}

export function validSeasonKey(key: string) {
  return /^\d{4}(01|04|07|10)$/.test(key)
}

export function parseSeasonKey(key: string): SeasonQuarter | null {
  if (!validSeasonKey(key)) return null
  return { year: Number(key.slice(0, 4)), month: Number(key.slice(4)) }
}

export function seasonStart(season: SeasonQuarter) {
  return new Date(Date.UTC(season.year, season.month - 1, 1) - HKT_OFFSET_MS)
}

export function nextSeason(season: SeasonQuarter): SeasonQuarter {
  if (season.month >= 10) return { year: season.year + 1, month: 1 }
  return { year: season.year, month: season.month + 3 }
}

export function prevSeason(season: SeasonQuarter): SeasonQuarter {
  if (season.month <= 1) return { year: season.year - 1, month: 10 }
  return { year: season.year, month: season.month - 3 }
}

export function currentSeason(now: Date): SeasonQuarter {
  const { year, month } = hktParts(now)
  const start = Math.floor((month - 1) / 3) * 3 + 1
  return { year, month: start }
}

function addMonths(date: Date, months: number) {
  const { year, month, day } = hktParts(date)
  const index = month - 1 + months
  const nextYear = year + Math.floor(index / 12)
  const nextMonth = ((index % 12) + 12) % 12
  return new Date(Date.UTC(nextYear, nextMonth, day) - HKT_OFFSET_MS)
}

// syncTargets matches the server: upcoming, current, and the previous season
// until one month after the previous season ends (Hong Kong time).
export function syncTargets(now: Date) {
  const current = currentSeason(now)
  const keys = [seasonKey(nextSeason(current)), seasonKey(current)]
  const previous = prevSeason(current)
  const cutoff = addMonths(seasonStart(nextSeason(previous)), 1)
  if (now.getTime() < cutoff.getTime()) keys.push(seasonKey(previous))
  return keys
}

// defaultSeasonKey opens a successfully synced upcoming or current season,
// otherwise the upcoming season during the 45 days before it starts.
export function defaultSeasonKey(
  now: Date,
  syncedOK: Record<string, boolean> | null | undefined,
) {
  const current = currentSeason(now)
  const upcoming = nextSeason(current)
  const ok = syncedOK ?? {}
  if (ok[seasonKey(upcoming)]) return seasonKey(upcoming)
  if (ok[seasonKey(current)]) return seasonKey(current)
  const start = seasonStart(upcoming)
  const untilStart = start.getTime() - now.getTime()
  if (now.getTime() < start.getTime() && untilStart <= 45 * DAY_MS) {
    return seasonKey(upcoming)
  }
  return seasonKey(current)
}

export function seasonLabel(key: string, storedLabel?: string) {
  if (storedLabel) return storedLabel
  const season = parseSeasonKey(key)
  if (!season) return key
  return `${season.year}年${season.month}月新番（${seasonNames[season.month]}）`
}

export function seasonChoices(now: Date, storedKeys: string[]) {
  const current = currentSeason(now)
  const keys = new Set<string>([
    ...storedKeys,
    seasonKey(prevSeason(current)),
    seasonKey(current),
    seasonKey(nextSeason(current)),
  ])
  return [...keys].filter(validSeasonKey).sort((a, b) => (a < b ? 1 : -1))
}

const categoryLabels: Record<string, string> = {
  原创动画: '原創動畫',
  漫画改编: '漫畫改編',
  小说改编: '小說改編',
  游戏改编: '遊戲改編',
  吉祥物形象: '吉祥物形象',
  绘本改编: '繪本改編',
  绘本改编动画: '繪本改編動畫',
}

// yuc.wiki uses a short name in the count line ("漫画改编") and a longer
// name on each card ("漫画改编动画"). Both display as the same group.
export function canonicalCategory(value: string) {
  if (categoryLabels[value]) return value
  if (value.endsWith('动画')) {
    const shorter = value.slice(0, -2)
    if (categoryLabels[shorter]) return shorter
  }
  return value
}

const footerKindLabels: Record<string, string> = {
  泡面番: '泡麵番',
  动态漫画: '動態漫畫',
  动态漫: '動態漫畫',
  限制级: '限制級',
}

export function categoryLabel(value: string) {
  return categoryLabels[canonicalCategory(value)] || value
}

export function footerKindLabel(value: string) {
  return footerKindLabels[value] || value
}

const categoryOrder = [
  '原创动画',
  '漫画改编',
  '小说改编',
  '游戏改编',
  '吉祥物形象',
  '绘本改编动画',
]

export function compareCategories(a: string, b: string) {
  const ai = categoryOrder.indexOf(canonicalCategory(a))
  const bi = categoryOrder.indexOf(canonicalCategory(b))
  if (ai === -1 && bi === -1) return a.localeCompare(b, 'zh')
  if (ai === -1) return 1
  if (bi === -1) return -1
  return ai - bi
}
