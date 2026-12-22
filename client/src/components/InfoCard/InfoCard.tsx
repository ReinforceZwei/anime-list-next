import type { ReactNode } from 'react'
import { Paper } from '@mantine/core'
import { InfoCardContext } from './InfoCardContext'
import type { InfoCardContextValue } from './InfoCardContext'
import type { TagRecord } from '../../types/anime'
import InfoCardPoster from './InfoCardPoster'
import InfoCardCloseButton from './InfoCardCloseButton'
import InfoCardContent from './InfoCardContent'
import InfoCardActionGroup from './InfoCardActionGroup'
import InfoCardEditButton from './InfoCardEditButton'
import InfoCardTitle from './InfoCardTitle'
import InfoCardStatus from './InfoCardStatus'
import InfoCardTags from './InfoCardTags'
import InfoCardRating from './InfoCardRating'
import InfoCardDateTime from './InfoCardDateTime'
import InfoCardTextSection from './InfoCardTextSection'
import InfoCardQuickActions from './InfoCardQuickActions'
import InfoCardRelatedSeasons from './InfoCardRelatedSeasons'
import InfoCardBangumiButton from './InfoCardBangumiButton'
import InfoCardTmdbButton from './InfoCardTmdbButton'
import InfoCardHistoryButton from './InfoCardHistoryButton'
import styles from './InfoCard.module.css'
import type { ActionButton } from '@/types/filter'

interface InfoCardProps extends Omit<InfoCardContextValue, 'tags'> {
  tags?: TagRecord[]
  children: ReactNode
}

const EMPTY_ACTION_BUTTONS: ActionButton[] = []
const EMPTY_TAG_MAP = new Map<string, TagRecord>()

function InfoCard({
  anime,
  tags = [],
  loading,
  posterUrl,
  posterUrlFull = null,
  hasTmdbId,
  onClose,
  onEdit,
  onPosterClick,
  onJumpTo,
  actionButtons = EMPTY_ACTION_BUTTONS,
  tagMap = EMPTY_TAG_MAP,
  showBuiltInActions = true,
  children,
}: InfoCardProps) {
  return (
    <InfoCardContext.Provider
      value={{
        anime,
        tags,
        loading,
        posterUrl,
        posterUrlFull,
        hasTmdbId,
        onClose,
        onEdit,
        onPosterClick,
        onJumpTo,
        actionButtons,
        tagMap,
        showBuiltInActions,
      }}
    >
      <Paper radius="md" shadow="xl" className={styles.card} withBorder>
        {children}
      </Paper>
    </InfoCardContext.Provider>
  )
}

InfoCard.Poster = InfoCardPoster
InfoCard.CloseButton = InfoCardCloseButton
InfoCard.Content = InfoCardContent
InfoCard.ActionGroup = InfoCardActionGroup
InfoCard.EditButton = InfoCardEditButton
InfoCard.Title = InfoCardTitle
InfoCard.Status = InfoCardStatus
InfoCard.Tags = InfoCardTags
InfoCard.Rating = InfoCardRating
InfoCard.DateTime = InfoCardDateTime
InfoCard.TextSection = InfoCardTextSection
InfoCard.QuickActions = InfoCardQuickActions
InfoCard.RelatedSeasons = InfoCardRelatedSeasons
InfoCard.BangumiButton = InfoCardBangumiButton
InfoCard.TmdbButton = InfoCardTmdbButton
InfoCard.HistoryButton = InfoCardHistoryButton

export default InfoCard
