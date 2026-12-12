import { api } from './client'

// ADR auth: read_only reads monitor status; read_write can also create
// monitors through the MCP server.
export type ApiKeyScope = 'read_only' | 'read_write'

export interface ApiKey {
  id: string
  label: string
  keyPrefix: string
  scope: ApiKeyScope
  createdAt: string
  lastUsedAt: string | null
}

export interface CreatedApiKey extends ApiKey {
  key: string
}

export const apiKeysApi = {
  list: () => api.get<ApiKey[]>('/api/v1/api-keys/'),
  create: (label: string, scope: ApiKeyScope) =>
    api.post<CreatedApiKey>('/api/v1/api-keys/', { label, scope }),
  revoke: (id: string) => api.delete(`/api/v1/api-keys/${id}`),
}
