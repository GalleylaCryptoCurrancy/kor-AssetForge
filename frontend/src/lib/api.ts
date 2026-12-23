export interface SearchableAsset {
  id: string | number;
  name: string;
  symbol?: string;
  owner?: string;
  tags?: string[];
  description?: string;
  price?: number;
}

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

/**
 * Searches assets via the backend `/api/v1/search/assets` endpoint.
 * Throws on non-OK responses so callers can fall back to client-side filtering.
 */
export async function searchAssets(
  query: string,
  signal?: AbortSignal
): Promise<SearchableAsset[]> {
  const params = new URLSearchParams({ q: query });
  const res = await fetch(`${API_BASE}/api/v1/search/assets?${params.toString()}`, {
    method: "GET",
    headers: { "Content-Type": "application/json" },
    signal,
  });

  if (!res.ok) {
    throw new Error(`Search API returned ${res.status}`);
  }

  const json = await res.json();
  if (Array.isArray(json)) return json;
  if (Array.isArray(json?.data)) return json.data;
  if (Array.isArray(json?.assets)) return json.assets;
  return [];
}
