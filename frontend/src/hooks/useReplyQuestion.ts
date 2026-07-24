import { useMutation, useQueryClient } from '@tanstack/react-query'

import { replyQuestion } from '../utils/api'
import { queryKeys } from './queryKeys'

export function useReplyQuestion(orderId: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ questionId, sellerId, body }: { questionId: string; sellerId: string; body: string }) =>
      replyQuestion(questionId, { sellerId, body }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.order(orderId) })
      queryClient.invalidateQueries({ queryKey: queryKeys.unresolvedQuestions })
    },
  })
}
