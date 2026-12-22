import { createFileRoute } from '@tanstack/react-router'
import { SeasonBrowser } from '@/components/season/SeasonBrowser'

export const Route = createFileRoute('/_auth/season')({
  component: SeasonBrowser,
})
