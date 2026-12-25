import { authFetch } from '../lib/common'

export interface PetReaction {
  id: string
  text: string
  sourceKind: 'inbox' | 'attention' | string
  sourceId?: string
  createdAt?: string
}

export interface PetFocusPayload {
  module: string
  objectType: string
  objectId: string
  mode: 'view' | 'edit'
  dwellMs: number
}

export interface PetAttentionPayload {
  focus: PetFocusPayload
  recent: PetFocusPayload[]
  activityState: 'active' | 'idle'
  idleMs: number
}

export async function listPetReactions(): Promise<PetReaction[]> {
  const resp = await authFetch('/api/pet/reactions')
  if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
  const body = await resp.json()
  const data = body.data ?? body
  return Array.isArray(data?.reactions) ? data.reactions : []
}

export async function postPetAttention(payload: PetAttentionPayload): Promise<void> {
  const resp = await authFetch('/api/pet/attention', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
}
