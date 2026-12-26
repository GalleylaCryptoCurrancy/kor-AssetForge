import AsyncStorage from '@react-native-async-storage/async-storage';
import {
  cacheGet,
  cacheSet,
  clearOfflineData,
  enqueueWrite,
  flushQueue,
  getQueue,
  isNetworkError,
  QueuedWrite,
} from '../storage';

jest.mock('@react-native-async-storage/async-storage', () =>
  require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);

const httpError = (status: number) => Object.assign(new Error(`HTTP ${status}`), { response: { status } });
const networkError = () => new Error('Network Error');

beforeEach(async () => {
  await AsyncStorage.clear();
});

describe('cache', () => {
  it('round-trips data with a timestamp', async () => {
    await cacheSet('portfolio', { total_value: 10 });
    const entry = await cacheGet<{ total_value: number }>('portfolio');
    expect(entry?.data).toEqual({ total_value: 10 });
    expect(typeof entry?.savedAt).toBe('number');
  });

  it('returns null for missing or corrupt entries', async () => {
    expect(await cacheGet('missing')).toBeNull();
    await AsyncStorage.setItem('offline:cache:bad', '{not json');
    expect(await cacheGet('bad')).toBeNull();
  });

  it('clearOfflineData removes only offline keys', async () => {
    await cacheSet('a', 1);
    await enqueueWrite({ method: 'post', url: '/trades' });
    await AsyncStorage.setItem('auth_token', 'keep');
    await clearOfflineData();
    expect(await cacheGet('a')).toBeNull();
    expect(await getQueue()).toEqual([]);
    expect(await AsyncStorage.getItem('auth_token')).toBe('keep');
  });
});

describe('isNetworkError', () => {
  it('treats errors without an HTTP response as network failures', () => {
    expect(isNetworkError(networkError())).toBe(true);
    expect(isNetworkError(httpError(500))).toBe(false);
    expect(isNetworkError(null)).toBe(false);
  });
});

describe('write queue', () => {
  it('appends writes in order with ids', async () => {
    const a = await enqueueWrite({ method: 'post', url: '/trades', data: { n: 1 } });
    const b = await enqueueWrite({ method: 'delete', url: '/watchlist/1' });
    const queue = await getQueue();
    expect(queue.map((w) => w.url)).toEqual(['/trades', '/watchlist/1']);
    expect(a.id).not.toEqual(b.id);
    expect(queue[0].data).toEqual({ n: 1 });
  });

  it('getQueue survives corrupt storage', async () => {
    await AsyncStorage.setItem('offline:queue', 'oops');
    expect(await getQueue()).toEqual([]);
  });

  it('flushes every write when the server accepts them', async () => {
    await enqueueWrite({ method: 'post', url: '/a' });
    await enqueueWrite({ method: 'post', url: '/b' });
    const send = jest.fn().mockResolvedValue(undefined);

    const result = await flushQueue(send);

    expect(send.mock.calls.map(([w]: [QueuedWrite]) => w.url)).toEqual(['/a', '/b']);
    expect(result.sent).toHaveLength(2);
    expect(result.remaining).toBe(0);
    expect(await getQueue()).toEqual([]);
  });

  it('drops writes the server rejects (server wins) and continues', async () => {
    await enqueueWrite({ method: 'post', url: '/conflict' });
    await enqueueWrite({ method: 'post', url: '/ok' });
    const send = jest.fn((w: QueuedWrite) => (w.url === '/conflict' ? Promise.reject(httpError(409)) : Promise.resolve()));

    const result = await flushQueue(send);

    expect(result.rejected.map((w) => w.url)).toEqual(['/conflict']);
    expect(result.sent.map((w) => w.url)).toEqual(['/ok']);
    expect(await getQueue()).toEqual([]);
  });

  it('stops on a network error or 5xx and keeps the rest in order', async () => {
    await enqueueWrite({ method: 'post', url: '/a' });
    await enqueueWrite({ method: 'post', url: '/b' });
    await enqueueWrite({ method: 'post', url: '/c' });
    const send = jest
      .fn()
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(networkError());

    const result = await flushQueue(send);

    expect(send).toHaveBeenCalledTimes(2);
    expect(result.remaining).toBe(2);
    expect((await getQueue()).map((w) => w.url)).toEqual(['/b', '/c']);

    const retry = jest.fn().mockRejectedValueOnce(httpError(503));
    await flushQueue(retry);
    expect((await getQueue()).map((w) => w.url)).toEqual(['/b', '/c']);
  });

  it('shares one flush between concurrent callers', async () => {
    await enqueueWrite({ method: 'post', url: '/once' });
    const send = jest.fn().mockResolvedValue(undefined);

    const [r1, r2] = await Promise.all([flushQueue(send), flushQueue(send)]);

    expect(send).toHaveBeenCalledTimes(1);
    expect(r1).toBe(r2);
  });
});
