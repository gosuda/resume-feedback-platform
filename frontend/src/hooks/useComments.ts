import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api, { getErrorMessage } from '@/services/api'
import type { Comment, CreateCommentRequest } from '@/types/api'

interface CommentsResponse {
  comments: Comment[]
}

export function useComments(packageId: string, paragraphId: string) {
  return useQuery({
    queryKey: ['comments', packageId, paragraphId],
    queryFn: async (): Promise<Comment[]> => {
      const response = await api.get<CommentsResponse>(
        `/packages/${packageId}/paragraphs/${paragraphId}/comments`
      )
      return response.data.comments
    },
    enabled: !!packageId && !!paragraphId,
  })
}

export function useCreateComment(packageId: string, paragraphId: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: CreateCommentRequest): Promise<Comment> => {
      const response = await api.post<Comment>(
        `/packages/${packageId}/paragraphs/${paragraphId}/comments`,
        data
      )
      return response.data
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['comments', packageId, paragraphId] })
      queryClient.invalidateQueries({ queryKey: ['package', packageId] })
    },
    onError: (error) => {
      console.error('Failed to create comment:', getErrorMessage(error))
    },
  })
}
