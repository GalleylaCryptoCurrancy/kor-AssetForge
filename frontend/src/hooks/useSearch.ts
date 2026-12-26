"use client";

import { useState, useEffect, useMemo } from "react";
import { useRouter, useSearchParams, usePathname } from "next/navigation";
import { searchAssets, SearchableAsset } from "@/lib/api";

/**
 * Debounced asset search hook with URL query persistence (`?q=`) and
 * automatic client-side fallback filtering when the backend search API is unavailable.
 *
 * Complexity:
 * - Time: O(N * M) worst-case for client-side fallback where N = assets, M = query length.
 * - Space: O(N) for filtered results array.
 */
export function useSearch<T extends SearchableAsset>(
  initialAssets: T[] = [],
  debounceMs = 300
) {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  const initialQuery = searchParams.get("q") ?? "";
  const [query, setQuery] = useState(initialQuery);
  const [debouncedQuery, setDebouncedQuery] = useState(initialQuery);
  const [results, setResults] = useState<T[]>(initialAssets);
  const [isSearching, setIsSearching] = useState(false);

  // Debounce query updates
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedQuery(query);
    }, debounceMs);
    return () => clearTimeout(timer);
  }, [query, debounceMs]);

  // Persist search query in URL for sharing
  useEffect(() => {
    const params = new URLSearchParams(searchParams.toString());
    if (debouncedQuery.trim()) {
      params.set("q", debouncedQuery.trim());
    } else {
      params.delete("q");
    }
    const nextUrl = params.toString() ? `${pathname}?${params.toString()}` : pathname;
    router.replace(nextUrl, { scroll: false });
  }, [debouncedQuery, pathname, router, searchParams]);

  // Client-side fallback filter
  const clientFiltered = useMemo(() => {
    const q = debouncedQuery.trim().toLowerCase();
    if (!q) return initialAssets;
    return initialAssets.filter((asset) => {
      const nameMatch = asset.name?.toLowerCase().includes(q);
      const ownerMatch = asset.owner?.toLowerCase().includes(q);
      const tagMatch = asset.tags?.some((t) => t.toLowerCase().includes(q));
      return Boolean(nameMatch || ownerMatch || tagMatch);
    });
  }, [debouncedQuery, initialAssets]);

  // Call backend search API with client-side fallback
  useEffect(() => {
    const q = debouncedQuery.trim();
    if (!q) {
      setResults(initialAssets);
      setIsSearching(false);
      return;
    }

    const controller = new AbortController();
    setIsSearching(true);

    searchAssets(q, controller.signal)
      .then((data) => {
        setResults(data as T[]);
      })
      .catch((err) => {
        if (err?.name === "AbortError") return;
        setResults(clientFiltered);
      })
      .finally(() => {
        setIsSearching(false);
      });

    return () => controller.abort();
  }, [debouncedQuery, initialAssets, clientFiltered]);

  return {
    query,
    setQuery,
    debouncedQuery,
    results,
    isSearching,
    clearSearch: () => setQuery(""),
  };
}
