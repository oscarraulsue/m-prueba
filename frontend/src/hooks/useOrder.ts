import { useQuery } from '@tanstack/react-query'

import { getOrder } from '../utils/api'
import { DETAIL_STALE_TIME_MS, queryKeys } from './queryKeys'

export function useOrder(orderId: string) {
  return useQuery({
    queryKey: queryKeys.order(orderId),
    queryFn: () => getOrder(orderId),
    enabled: Boolean(orderId),
    staleTime: DETAIL_STALE_TIME_MS,
  })
}
