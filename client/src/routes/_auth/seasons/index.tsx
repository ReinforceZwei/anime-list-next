import { useEffect } from 'react'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { Center, Loader } from '@mantine/core'
import { useSeasonList } from '@/hooks/useSeasons'
import { defaultSeasonKey } from '@/lib/seasonCalendar'

export const Route = createFileRoute('/_auth/seasons/')({
  component: SeasonIndex,
})

function SeasonIndex() {
  const { data, isLoading } = useSeasonList()
  const navigate = useNavigate()

  useEffect(() => {
    if (isLoading) return
    const synced: Record<string, boolean> = {}
    for (const season of data ?? []) {
      if (season.status === 'ok' && season.contentHash) synced[season.key] = true
    }
    const seasonKey = defaultSeasonKey(new Date(), synced)
    navigate({ to: '/seasons/$seasonKey', params: { seasonKey }, replace: true })
  }, [data, isLoading, navigate])

  return (
    <Center h="100vh">
      <Loader />
    </Center>
  )
}
