import { useMutation, useQueryClient } from '@tanstack/react-query'

import { resolveQuestion } from '../utils/api'
import { queryKeys } from './queryKeys'

export function useResolveQuestion(orderId: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (questionId: string) => resolveQuestion(questionId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.order(orderId) })
      queryClient.invalidateQueries({ queryKey: queryKeys.unresolvedQuestions })
    },
  })
}
