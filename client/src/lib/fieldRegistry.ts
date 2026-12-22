import type { FilterableField, FilterOperator } from '@/types/filter'

export type FieldType = 'select' | 'text' | 'number' | 'date' | 'tags'
export type CollectionFieldType = FieldType | 'boolean'

export interface FieldOption {
  value: string
  label: string
}

export interface CollectionFieldMeta {
  field: string
  label: string
  type: CollectionFieldType
  options?: FieldOption[]
  /** Present only when the field is exposed in FilterBuilder */
  operators?: FilterOperator[]
}

export interface FieldDef {
  field: FilterableField
  label: string
  type: FieldType
  operators: FilterOperator[]
  /** Options for select fields */
  options?: FieldOption[]
}

type AnimeFieldMeta =
  | FieldDef
  | {
      field: 'tmdbId' | 'tmdbSeasonNumber'
      label: string
      type: CollectionFieldType
      options?: FieldOption[]
      operators?: undefined
    }

export const SELECT_STATUS_OPTIONS: FieldOption[] = [
  { value: 'planned', label: '待看' },
  { value: 'watching', label: '觀看中' },
  { value: 'completed', label: '已看完' },
  { value: 'dropped', label: '棄番' },
]

export const SELECT_DOWNLOAD_OPTIONS: FieldOption[] = [
  { value: 'pending', label: '等待下載' },
  { value: 'downloading', label: '下載中' },
  { value: 'downloaded', label: '已下載' },
]

export const SELECT_MEDIA_OPTIONS: FieldOption[] = [
  { value: 'tv', label: '電視（TV）' },
  { value: 'movie', label: '電影（Movie）' },
]

const TEXT_OPERATORS: FilterOperator[] = [
  'contains',
  'notContains',
  'eq',
  'neq',
  'isEmpty',
  'isNotEmpty',
]

const NUMBER_OPERATORS: FilterOperator[] = [
  'eq',
  'neq',
  'gt',
  'gte',
  'lt',
  'lte',
  'between',
  'isEmpty',
  'isNotEmpty',
]

const DATE_OPERATORS: FilterOperator[] = [
  'before',
  'after',
  'between',
  'isEmpty',
  'isNotEmpty',
]

const SELECT_OPERATORS: FilterOperator[] = [
  'eq',
  'neq',
  'in',
  'notIn',
  'isEmpty',
  'isNotEmpty',
]

const MEDIA_TYPE_OPERATORS: FilterOperator[] = [
  'eq',
  'neq',
  'isEmpty',
  'isNotEmpty',
]

const TAGS_OPERATORS: FilterOperator[] = [
  'containsAll',
  'notContainsAll',
  'containsAny',
  'notContainsAny',
  'isEmpty',
  'isNotEmpty',
]

export const ANIME_FIELDS: AnimeFieldMeta[] = [
  // Select fields
  {
    field: 'status',
    label: '狀態',
    type: 'select',
    operators: SELECT_OPERATORS,
    options: SELECT_STATUS_OPTIONS,
  },
  {
    field: 'downloadStatus',
    label: '下載狀態',
    type: 'select',
    operators: SELECT_OPERATORS,
    options: SELECT_DOWNLOAD_OPTIONS,
  },
  {
    field: 'tmdbMediaType',
    label: '媒體類型',
    type: 'select',
    operators: MEDIA_TYPE_OPERATORS,
    options: SELECT_MEDIA_OPTIONS,
  },
  // Number fields
  {
    field: 'rating',
    label: '評分',
    type: 'number',
    operators: NUMBER_OPERATORS,
  },
  {
    field: 'tmdbId',
    label: 'TMDb ID',
    type: 'number',
  },
  {
    field: 'tmdbSeasonNumber',
    label: 'TMDb 季數',
    type: 'number',
  },
  {
    field: 'bangumiId',
    label: 'Bangumi ID',
    type: 'number',
    operators: NUMBER_OPERATORS,
  },
  // Date fields
  {
    field: 'startedAt',
    label: '開始日期',
    type: 'date',
    operators: DATE_OPERATORS,
  },
  {
    field: 'completedAt',
    label: '完成日期',
    type: 'date',
    operators: DATE_OPERATORS,
  },
  {
    field: 'created',
    label: '建立日期',
    type: 'date',
    operators: DATE_OPERATORS,
  },
  {
    field: 'updated',
    label: '更新日期',
    type: 'date',
    operators: DATE_OPERATORS,
  },
  // Text fields
  {
    field: 'cachedTitle',
    label: '標題',
    type: 'text',
    operators: TEXT_OPERATORS,
  },
  {
    field: 'cachedSeasonName',
    label: '季名',
    type: 'text',
    operators: TEXT_OPERATORS,
  },
  {
    field: 'customName',
    label: '自訂名稱',
    type: 'text',
    operators: TEXT_OPERATORS,
  },
  { field: 'comment', label: '心得', type: 'text', operators: TEXT_OPERATORS },
  { field: 'remark', label: '備註', type: 'text', operators: TEXT_OPERATORS },
  // Tags
  { field: 'tags', label: '標籤', type: 'tags', operators: TAGS_OPERATORS },
]

export const TAG_FIELDS: CollectionFieldMeta[] = [
  { field: 'name', label: '名稱', type: 'text' },
  { field: 'color', label: '顏色', type: 'text' },
  { field: 'weight', label: '權重', type: 'number' },
  { field: 'hidden', label: '隱藏', type: 'boolean' },
]

export const COLLECTION_FIELDS: Record<string, CollectionFieldMeta[]> = {
  animes: ANIME_FIELDS,
  tags: TAG_FIELDS,
}

const COLLECTION_FIELD_MAPS = new Map<
  string,
  Map<string, CollectionFieldMeta>
>(
  Object.entries(COLLECTION_FIELDS).map(([collection, fields]) => [
    collection,
    new Map(fields.map((def) => [def.field, def])),
  ]),
)

export function getCollectionFieldMeta(
  collection: string,
  field: string,
): CollectionFieldMeta | undefined {
  return COLLECTION_FIELD_MAPS.get(collection)?.get(field)
}

function isFilterableField(def: AnimeFieldMeta): def is FieldDef {
  return Array.isArray(def.operators)
}

export const FIELD_REGISTRY: FieldDef[] = ANIME_FIELDS.filter(isFilterableField)

export const FIELD_MAP = new Map<FilterableField, FieldDef>(
  FIELD_REGISTRY.map((def) => [def.field, def]),
)

export function getFieldDef(field: FilterableField): FieldDef | undefined {
  return FIELD_MAP.get(field)
}

/**
 * Get the operators available for a given field.
 */
export function getOperatorsForField(field: FilterableField): FilterOperator[] {
  return FIELD_MAP.get(field)?.operators ?? []
}

/**
 * Human-readable label for an operator.
 */
export function getOperatorLabel(op: FilterOperator): string {
  const labels: Record<FilterOperator, string> = {
    eq: '等於',
    neq: '不等於',
    contains: '包含',
    notContains: '不包含',
    gt: '大於',
    gte: '大於等於',
    lt: '小於',
    lte: '小於等於',
    between: '介於',
    before: '早於',
    after: '晚於',
    in: '在',
    notIn: '不在',
    isEmpty: '為空',
    isNotEmpty: '非空',
    containsAll: '包含全部',
    containsAny: '包含任一',
    notContainsAll: '不含全部',
    notContainsAny: '不含任一',
  }
  return labels[op] ?? op
}

/**
 * Whether the operator requires a single value or a range.
 */
export function operatorNeedsRange(op: FilterOperator): boolean {
  return op === 'between'
}

/**
 * Whether the operator needs no value input (isEmpty/isNotEmpty).
 */
export function operatorNeedsNoValue(op: FilterOperator): boolean {
  return op === 'isEmpty' || op === 'isNotEmpty'
}

/**
 * Classify the value shape an operator expects.
 * - 'none': isEmpty / isNotEmpty
 * - 'scalar': single string or number
 * - 'array': string[] (in, notIn, containsAll, containsAny)
 * - 'tuple': [string, string] (between)
 */
export type ValueShape = 'none' | 'scalar' | 'array' | 'tuple'

export function getValueShape(op: FilterOperator): ValueShape {
  if (operatorNeedsNoValue(op)) return 'none'
  if (operatorNeedsRange(op)) return 'tuple'
  switch (op) {
    case 'in':
    case 'notIn':
    case 'containsAll':
    case 'containsAny':
    case 'notContainsAll':
    case 'notContainsAny':
      return 'array'
    default:
      return 'scalar'
  }
}

/**
 * Return the proper empty/default value for a given operator's shape.
 * Use this when switching operators to avoid leaking a stale value
 * whose shape is incompatible with the new operator.
 */
export function getDefaultValueForOperator(
  op: FilterOperator,
): import('@/types/filter').FilterValue {
  switch (getValueShape(op)) {
    case 'none':
      return null
    case 'tuple':
      return ['', '']
    case 'array':
      return []
    case 'scalar':
      return ''
  }
}
