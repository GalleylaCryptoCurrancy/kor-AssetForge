import AsyncStorage from '@react-native-async-storage/async-storage';
import api from '../../services/api';
import { cacheSet, getQueue } from '../../services/storage';
import { fetchWithCache, writeOrQueue } from '../useAssets';
import { isOfflineState } from '../useOffline';
import type { NetInfoState } from '@react-native-community/netinfo';

jest.mock('@react-native-async-storage/async-storage', () =>
  require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);
jest.mock('@react-native-community/netinfo', () => require('@react-native-community/netinfo/jest/netinfo-mock'));
jest.mock('../../services/api', () => ({ __esModule: true, default: { get: jest.fn(), request: jest.fn() } }));

const mockedApi = api as unknown as { request: jest.Mock };
const httpError = (status: number) => Object.assign(new Error(`HTTP ${status}`), { response: { status } });

beforeEach(async () => {
  await AsyncStorage.clear();
  jest.clearAllMocks();
});

describe('fetchWithCache', () => {
  it('returns fresh data and stores it', async () => {
    const result = await fetchWithCache('assets:x', () => Promise.resolve({ assets: [1] }));
    expect(result).toMatchObject({ data: { assets: [1] }, fromCache: false });

    const offline = await fetchWithCache('assets:x', () => Promise.reject(new Error('Network Error')));
    expect(offline).toMatchObject({ data: { assets: [1] }, fromCache: true });
  });

  it('rethrows a network error when nothing is cached', async () => {
    await expect(fetchWithCache('empty', () => Promise.reject(new Error('Network Error')))).rejects.toThrow('Network Error');
  });

  it('does not mask server errors with cached data', async () => {
    await cacheSet('portfolio', { total_value: 1 });
    await expect(fetchWithCache('portfolio', () => Promise.reject(httpError(500)))).rejects.toThrow('HTTP 500');
  });
});

describe('writeOrQueue', () => {
  const trade = { method: 'post' as const, url: '/trades', data: { asset_id: 1 } };

  it('sends immediately when online', async () => {
    mockedApi.request.mockResolvedValue({ data: {} });
    await expect(writeOrQueue(trade)).resolves.toEqual({ queued: false });
    expect(mockedApi.request).toHaveBeenCalledWith({ method: 'post', url: '/trades', data: { asset_id: 1 } });
    expect(await getQueue()).toEqual([]);
  });

  it('queues the write when the server is unreachable', async () => {
    mockedApi.request.mockRejectedValue(new Error('Network Error'));
    await expect(writeOrQueue(trade)).resolves.toEqual({ queued: true });
    const queue = await getQueue();
    expect(queue).toHaveLength(1);
    expect(queue[0]).toMatchObject(trade);
  });

  it('surfaces server errors without queueing', async () => {
    mockedApi.request.mockRejectedValue(httpError(422));
    await expect(writeOrQueue(trade)).rejects.toThrow('HTTP 422');
    expect(await getQueue()).toEqual([]);
  });
});

describe('isOfflineState', () => {
  const state = (isConnected: boolean | null, isInternetReachable: boolean | null) =>
    ({ isConnected, isInternetReachable } as NetInfoState);

  it('is offline only when connectivity is known to be missing', () => {
    expect(isOfflineState(state(true, true))).toBe(false);
    expect(isOfflineState(state(true, null))).toBe(false);
    expect(isOfflineState(state(false, null))).toBe(true);
    expect(isOfflineState(state(true, false))).toBe(true);
  });
});
