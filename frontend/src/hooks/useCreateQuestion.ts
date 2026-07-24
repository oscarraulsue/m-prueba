import { useMutation, useQueryClient } from '@tanstack/react-query'

import { createQuestion, type CreateQuestionBody } from '../utils/api'
import { queryKeys } from './queryKeys'

// Invalidates: order (its questions list changed) + unresolvedQuestions
// (the new question may enter the ranked queue) + sellerOrdersRoot (the
// order's question count badge may change in list views).
export function useCreateQuestion() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ orderId, body }: { orderId: string; body: CreateQuestionBody }) =>
      createQuestion(orderId, body),
    onSuccess: (_data, variables) => {
      queryClient.invalidateQueries({ queryKey: queryKeys.order(variables.orderId) })
      queryClient.invalidateQueries({ queryKey: queryKeys.unresolvedQuestions })
      queryClient.invalidateQueries({ queryKey: ['sellerOrders'] })
    },
  })
}
