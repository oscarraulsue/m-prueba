import { useMutation, useQueryClient } from '@tanstack/react-query'

import { updateOrderStatus, type UpdateOrderStatusBody } from '../utils/api'
import { queryKeys } from './queryKeys'

export function useUpdateOrderStatus() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ orderId, status }: { orderId: string; status: UpdateOrderStatusBody['status'] }) =>
      updateOrderStatus(orderId, { status }),
    onSuccess: (_data, variables) => {
      queryClient.invalidateQueries({ queryKey: queryKeys.order(variables.orderId) })
      queryClient.invalidateQueries({ queryKey: ['sellerOrders'] })
      queryClient.invalidateQueries({ queryKey: queryKeys.unresolvedQuestions })
    },
  })
}
