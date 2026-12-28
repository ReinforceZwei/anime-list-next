import type { RecordModel } from 'pocketbase'

/**
 * Record shape for the plugin-managed `apiKeys` collection.
 * Field names follow the plugin schema (`expires_at`, `key_prefix`), not the
 * app's usual lowerCamelCase collections.
 */
export interface ApiKeyRecord extends RecordModel {
  name: string
  user: string
  disabled: boolean
  expires_at: string
  key_prefix: string
  /** Present only on the create response. Never stored or returned again. */
  key?: string
}

export interface ApiKeyCreateInput {
  name: string
  expires_at?: string
}

export interface ApiKeyUpdateInput {
  id: string
  name?: string
  disabled?: boolean
  expires_at?: string
}
