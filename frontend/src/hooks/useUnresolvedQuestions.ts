import { useQuery } from '@tanstack/react-query'

import { listUnresolvedQuestions } from '../utils/api'
import { LIST_STALE_TIME_MS, queryKeys } from './queryKeys'

export function useUnresolvedQuestions() {
  return useQuery({
    queryKey: queryKeys.unresolvedQuestions,
    queryFn: listUnresolvedQuestions,
    staleTime: LIST_STALE_TIME_MS,
  })
}
