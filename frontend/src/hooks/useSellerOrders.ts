import { useQuery } from '@tanstack/react-query'

import { listSellerOrders, type OrderFilters } from '../utils/api'
import { LIST_STALE_TIME_MS, queryKeys } from './queryKeys'

export function useSellerOrders(sellerId: string, filters: OrderFilters) {
  return useQuery({
    queryKey: queryKeys.sellerOrders(sellerId, filters),
    queryFn: () => listSellerOrders(sellerId, filters),
    enabled: Boolean(sellerId),
    staleTime: LIST_STALE_TIME_MS,
  })
}
