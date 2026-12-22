import { pb, Collections } from '@/lib/pb'
import type { TagRecord } from '@/types/anime'

/**
 * Check-then-create for a season tag. Tags have no unique index on
 * (userId, name), so this is the only place that pair is created.
 * New tags use the same empty color and zero weight as a blank tag form.
 */
export async function ensureSeasonTag(
  userId: string,
  name: string,
): Promise<TagRecord> {
  const existing = await pb.collection<TagRecord>(Collections.Tags).getFullList({
    filter: pb.filter('userId = {:userId} && name = {:name}', { userId, name }),
    requestKey: null,
  })
  if (existing[0]) return existing[0]
  return pb.collection<TagRecord>(Collections.Tags).create({
    userId,
    name,
    color: '',
    weight: 0,
    hidden: false,
  })
}
