import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api from '@/services/api'
import type {
  CreatePackageRequest,
  Package,
  PackageSummary,
  PackageDetail,
} from '@/types/api'

export function useMyPackages() {
  return useQuery({
    queryKey: ['myPackages'],
    queryFn: async (): Promise<{ packages: PackageSummary[]; count: number }> => {
      const response = await api.get('/packages')
      return response.data
    },
  })
}

export function usePackageDetail(packageId: string | undefined) {
  return useQuery({
    queryKey: ['package', packageId],
    queryFn: async (): Promise<PackageDetail> => {
      const response = await api.get(`/packages/${packageId}`)
      return response.data
    },
    enabled: !!packageId,
  })
}

export function useCreatePackage() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: CreatePackageRequest): Promise<Package> => {
      const response = await api.post('/packages', data)
      return response.data
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['myPackages'] })
      queryClient.invalidateQueries({ queryKey: ['feed'] })
    },
  })
}

export function useDeletePackage() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (packageId: string): Promise<void> => {
      await api.delete(`/packages/${packageId}`)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['myPackages'] })
      queryClient.invalidateQueries({ queryKey: ['feed'] })
    },
  })
}
