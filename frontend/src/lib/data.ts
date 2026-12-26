import { SearchableAsset } from "@/lib/api";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

/**
 * Server-side data fetching for React Server Components.
 * Uses Next.js ISR revalidation (60s) to avoid redundant backend calls.
 */
export async function fetchAssetsServer(): Promise<SearchableAsset[]> {
  try {
    const res = await fetch(`${API_BASE}/api/v1/assets`, {
      next: { revalidate: 60 },
    });
    if (!res.ok) return [];
    const json = await res.json();
    if (Array.isArray(json)) return json;
    if (Array.isArray(json?.data)) return json.data;
    return [];
  } catch {
    return [];
  }
}
