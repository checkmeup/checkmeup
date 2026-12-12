import { useQuery } from '@tanstack/vue-query'
import { api } from '@/api/client'
import type { PlatformStats } from '@/lib/platformStats'

// Checkmeup's platform-wide totals (GET /api/v1/stats). One query key, so the
// landing hero and the founder card share one request.
export function usePlatformStats() {
  return useQuery({
    queryKey: ['platform-stats'],
    queryFn: () => api.get<PlatformStats>('/api/v1/stats'),
  })
}
