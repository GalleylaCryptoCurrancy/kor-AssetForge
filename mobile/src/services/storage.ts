import AsyncStorage from '@react-native-async-storage/async-storage';

const CACHE_PREFIX = 'offline:cache:';
const QUEUE_KEY = 'offline:queue';

export interface CachedEntry<T> {
  data: T;
  savedAt: number;
}

export interface QueuedWrite {
  id: string;
  method: 'post' | 'put' | 'patch' | 'delete';
  url: string;
  data?: unknown;
  createdAt: number;
}

export interface FlushResult {
  sent: QueuedWrite[];
  rejected: QueuedWrite[];
  remaining: number;
}

type HttpError = { response?: { status: number } };

// A request that never reached the server (no HTTP response) is a
// connectivity failure; anything with a status came back from the server.
export function isNetworkError(error: unknown): boolean {
  return typeof error === 'object' && error !== null && !(error as HttpError).response;
}

export async function cacheSet<T>(key: string, data: T): Promise<void> {
  const entry: CachedEntry<T> = { data, savedAt: Date.now() };
  await AsyncStorage.setItem(CACHE_PREFIX + key, JSON.stringify(entry));
}

export async function cacheGet<T>(key: string): Promise<CachedEntry<T> | null> {
  const raw = await AsyncStorage.getItem(CACHE_PREFIX + key);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as CachedEntry<T>;
  } catch {
    return null;
  }
}

export async function clearOfflineData(): Promise<void> {
  const keys = await AsyncStorage.getAllKeys();
  await AsyncStorage.multiRemove(keys.filter((k) => k.startsWith(CACHE_PREFIX) || k === QUEUE_KEY));
}

export async function getQueue(): Promise<QueuedWrite[]> {
  const raw = await AsyncStorage.getItem(QUEUE_KEY);
  if (!raw) return [];
  try {
    return JSON.parse(raw) as QueuedWrite[];
  } catch {
    return [];
  }
}

export async function enqueueWrite(op: Omit<QueuedWrite, 'id' | 'createdAt'>): Promise<QueuedWrite> {
  const write: QueuedWrite = {
    ...op,
    id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
    createdAt: Date.now(),
  };
  const queue = await getQueue();
  await AsyncStorage.setItem(QUEUE_KEY, JSON.stringify([...queue, write]));
  return write;
}

let flushing: Promise<FlushResult> | null = null;

// Replays queued writes in order. Conflict policy is server-wins: a write the
// server answers with a 4xx (validation, 409 conflict, stale price) is dropped
// and reported in `rejected`. A network error or 5xx stops the flush and keeps
// that write and everything after it for the next reconnect.
export function flushQueue(send: (write: QueuedWrite) => Promise<unknown>): Promise<FlushResult> {
  if (!flushing) {
    flushing = doFlush(send).finally(() => {
      flushing = null;
    });
  }
  return flushing;
}

async function doFlush(send: (write: QueuedWrite) => Promise<unknown>): Promise<FlushResult> {
  const queue = await getQueue();
  const sent: QueuedWrite[] = [];
  const rejected: QueuedWrite[] = [];
  let i = 0;
  for (; i < queue.length; i++) {
    try {
      await send(queue[i]);
      sent.push(queue[i]);
    } catch (error) {
      const status = (error as HttpError).response?.status ?? 0;
      if (status >= 400 && status < 500) {
        rejected.push(queue[i]);
        continue;
      }
      break;
    }
  }
  const remaining = queue.slice(i);
  await AsyncStorage.setItem(QUEUE_KEY, JSON.stringify(remaining));
  return { sent, rejected, remaining: remaining.length };
}
