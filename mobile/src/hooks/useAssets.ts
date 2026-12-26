import { useQuery } from 'react-query';
import api from '../services/api';
import { cacheGet, cacheSet, enqueueWrite, isNetworkError, QueuedWrite } from '../services/storage';

export interface CachedResult<T> {
  data: T;
  fromCache: boolean;
  savedAt: number;
}

// Fetches from the API and keeps the last good response in local storage.
// When the request can't reach the server, the stored copy is returned with
// fromCache=true so the screen stays usable offline (read-only).
export async function fetchWithCache<T>(key: string, fetcher: () => Promise<T>): Promise<CachedResult<T>> {
  try {
    const data = await fetcher();
    await cacheSet(key, data);
    return { data, fromCache: false, savedAt: Date.now() };
  } catch (error) {
    if (isNetworkError(error)) {
      const cached = await cacheGet<T>(key);
      if (cached) return { data: cached.data, fromCache: true, savedAt: cached.savedAt };
    }
    throw error;
  }
}

export interface MarketplaceParams {
  q?: string;
  asset_type?: string;
  limit?: number;
  page?: number;
}

export function useMarketplaceAssets(params: MarketplaceParams) {
  const key = `assets:${JSON.stringify(params)}`;
  return useQuery(['assets', params], () =>
    fetchWithCache(key, () => api.get('/assets/search', { params }).then((r) => r.data)),
  );
}

export function usePortfolio() {
  return useQuery(['portfolio'], () =>
    fetchWithCache('portfolio', () => api.get('/portfolio').then((r) => r.data)),
  );
}

// Sends a write now, or queues it for replay on reconnect when the server
// can't be reached. Server errors are thrown as usual.
export async function writeOrQueue(op: Omit<QueuedWrite, 'id' | 'createdAt'>): Promise<{ queued: boolean }> {
  try {
    await api.request({ method: op.method, url: op.url, data: op.data });
    return { queued: false };
  } catch (error) {
    if (!isNetworkError(error)) throw error;
    await enqueueWrite(op);
    return { queued: true };
  }
}
