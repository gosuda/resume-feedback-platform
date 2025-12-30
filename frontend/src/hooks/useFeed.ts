import { useInfiniteQuery } from '@tanstack/react-query'
import api from '@/services/api'
import type { FeedItem } from '@/types/api'

interface FeedResponse {
  items: FeedItem[]
  nextCursor: string | null
}

export function useFeed() {
  return useInfiniteQuery({
    queryKey: ['feed'],
    queryFn: async ({ pageParam }): Promise<FeedResponse> => {
      const params = new URLSearchParams()
      if (pageParam) {
        params.set('cursor', pageParam)
      }
      params.set('limit', '20')

      const response = await api.get(`/feed?${params.toString()}`)
      return response.data
    },
    getNextPageParam: (lastPage) => lastPage.nextCursor ?? undefined,
    initialPageParam: undefined as string | undefined,
  })
}
