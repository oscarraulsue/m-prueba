import type { OrderFilters } from '../utils/api'

export const LIST_STALE_TIME_MS = 30_000
export const DETAIL_STALE_TIME_MS = 15_000

export const queryKeys = {
  sellerOrdersRoot: (sellerId: string) => ['sellerOrders', sellerId] as const,
  sellerOrders: (sellerId: string, filters: OrderFilters) =>
    ['sellerOrders', sellerId, filters] as const,
  order: (orderId: string) => ['order', orderId] as const,
  unresolvedQuestions: ['unresolvedQuestions'] as const,
}
