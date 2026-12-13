import { api } from './client'
import type { Provider } from '@/lib/providerSignIn'

export const authApi = {
  // The sign-in providers that are on (PRD accounts): a provider without its
  // client ID and secret on the server shows no button.
  providers: () => api.get<{ providers: Provider[] }>('/api/v1/auth/providers'),
}
