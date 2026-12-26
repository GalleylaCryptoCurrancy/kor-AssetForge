"use client"

import { useCallback, useEffect, useState } from "react"

export interface PaginationMetadata {
  page: number
  limit: number
  total_count: number
  total_pages: number
  next_page?: number
  prev_page?: number
}

export interface PaginatedResponse<T> extends PaginationMetadata {
  data: T[]
}

interface UsePaginationOptions<T> {
  endpoint: string
  pageSize?: number
  fetcher?: (url: string) => Promise<PaginatedResponse<T>>
}

export function usePagination<T>({ endpoint, pageSize = 20, fetcher }: UsePaginationOptions<T>) {
  const [page, setPage] = useState(1)
  const [result, setResult] = useState<PaginatedResponse<T> | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const url = new URL(endpoint, typeof window === "undefined" ? "http://localhost" : window.location.origin)
      url.searchParams.set("page", String(page))
      url.searchParams.set("limit", String(Math.min(Math.max(pageSize, 1), 100)))
      const response = fetcher
        ? await fetcher(url.toString())
        : await fetch(url.toString()).then(async (res) => {
            if (!res.ok) throw new Error(`Pagination request failed: ${res.status}`)
            return res.json() as Promise<PaginatedResponse<T>>
          })
      setResult(response)
    } catch (cause) {
      setError(cause instanceof Error ? cause : new Error("Pagination request failed"))
    } finally {
      setLoading(false)
    }
  }, [endpoint, fetcher, page, pageSize])

  useEffect(() => { void load() }, [load])

  return {
    data: result?.data ?? [],
    metadata: result,
    loading,
    error,
    page,
    setPage,
    next: () => setPage((current) => current + 1),
    previous: () => setPage((current) => Math.max(1, current - 1)),
    refresh: load,
  }
}
