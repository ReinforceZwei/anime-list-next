import { describe, expect, it } from 'vitest'
import {
  categoryLabel,
  defaultSeasonKey,
  seasonChoices,
  syncTargets,
  validSeasonKey,
} from '@/lib/seasonCalendar'

describe('season calendar', () => {
  const dec = new Date('2026-12-16T04:00:00Z')
  const jan = new Date('2027-01-15T00:00:00Z')
  const feb = new Date('2027-01-31T16:00:00Z')

  it('checks the upcoming, current, and previous seasons', () => {
    expect(syncTargets(dec).join(',')).toBe('202701,202610')
    expect(syncTargets(jan).join(',')).toBe('202704,202701,202610')
    expect(syncTargets(feb).join(',')).toBe('202704,202701')
  })

  it('opens the upcoming season in the 45 days before it starts', () => {
    expect(defaultSeasonKey(dec, {})).toBe('202701')
    expect(defaultSeasonKey(feb, {})).toBe('202701')
    expect(defaultSeasonKey(feb, { '202704': true })).toBe('202704')
  })

  it('accepts only quarter keys', () => {
    expect(validSeasonKey('202701')).toBe(true)
    expect(validSeasonKey('202702')).toBe(false)
    expect(validSeasonKey('20271')).toBe(false)
  })

  it('maps the long yuc category names onto the short ones', () => {
    expect(categoryLabel('漫画改编动画')).toBe('漫畫改編')
    expect(categoryLabel('小说改编动画')).toBe('小說改編')
    expect(categoryLabel('游戏改编动画')).toBe('遊戲改編')
    expect(categoryLabel('原创动画')).toBe('原創動畫')
  })

  it('offers stored seasons plus the surrounding quarters', () => {
    expect(seasonChoices(dec, ['202607'])).toEqual([
      '202701',
      '202610',
      '202607',
    ])
  })
})
