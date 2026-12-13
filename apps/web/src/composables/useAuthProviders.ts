import { useQuery } from '@tanstack/vue-query'
import { authApi } from '@/api/auth'

export function useAuthProviders() {
  return useQuery({
    queryKey: ['auth-providers'],
    queryFn: authApi.providers,
    select: (data) => data.providers,
    staleTime: Infinity,
  })
}
