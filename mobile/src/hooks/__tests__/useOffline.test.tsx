import React from 'react';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import { QueryClient, QueryClientProvider } from 'react-query';
import NetInfo, { NetInfoState } from '@react-native-community/netinfo';
import { flushQueue } from '../../services/storage';
import api from '../../services/api';
import { useOffline } from '../useOffline';
import { useMarketplaceAssets, usePortfolio } from '../useAssets';

jest.mock('@react-native-async-storage/async-storage', () =>
  require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);
jest.mock('@react-native-community/netinfo', () => ({ __esModule: true, default: { addEventListener: jest.fn() } }));
jest.mock('../../services/api', () => ({ __esModule: true, default: { get: jest.fn(), request: jest.fn() } }));
jest.mock('../../services/storage', () => ({
  ...jest.requireActual('../../services/storage'),
  flushQueue: jest.fn(),
}));

const mockedFlush = flushQueue as jest.Mock;
const mockedApi = api as unknown as { get: jest.Mock; request: jest.Mock };
jest.setTimeout(30000);

let emit: (s: Partial<NetInfoState>) => void;

const newClient = () => new QueryClient({ defaultOptions: { queries: { retry: false, cacheTime: 0 } } });

function wrapperWith(client: QueryClient) {
  return ({ children }: { children: React.ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
}

beforeEach(() => {
  jest.clearAllMocks();
  (NetInfo.addEventListener as jest.Mock).mockImplementation((listener) => {
    emit = (s) => listener(s as NetInfoState);
    return jest.fn();
  });
  mockedFlush.mockResolvedValue({ sent: [], rejected: [], remaining: 0 });
});

describe('useOffline', () => {
  it('reports status and syncs queued writes when connectivity returns', async () => {
    const client = newClient();
    const invalidate = jest.spyOn(client, 'invalidateQueries');
    const onSynced = jest.fn();
    const { result } = renderHook(() => useOffline(onSynced), { wrapper: wrapperWith(client) });

    act(() => emit({ isConnected: false, isInternetReachable: false }));
    expect(result.current.isOffline).toBe(true);
    expect(mockedFlush).not.toHaveBeenCalled();

    act(() => emit({ isConnected: true, isInternetReachable: true }));
    expect(result.current.isOffline).toBe(false);
    await waitFor(() => expect(onSynced).toHaveBeenCalledWith({ sent: [], rejected: [], remaining: 0 }), { timeout: 15000 });
    expect(mockedFlush).toHaveBeenCalledTimes(1);
    expect(invalidate).toHaveBeenCalled();

    const send = mockedFlush.mock.calls[0][0];
    mockedApi.request.mockResolvedValue({});
    await send({ method: 'post', url: '/trades', data: { a: 1 } });
    expect(mockedApi.request).toHaveBeenCalledWith({ method: 'post', url: '/trades', data: { a: 1 } });
  });

  it('does not sync when it was never offline', () => {
    renderHook(() => useOffline(), { wrapper: wrapperWith(newClient()) });
    act(() => emit({ isConnected: true, isInternetReachable: true }));
    expect(mockedFlush).not.toHaveBeenCalled();
  });
});

describe('screen data hooks', () => {
  it('useMarketplaceAssets requests the search endpoint with params', async () => {
    mockedApi.get.mockResolvedValue({ data: { assets: [{ id: 1 }] } });
    const params = { q: 'solar', limit: 50, page: 1 };
    const { result } = renderHook(() => useMarketplaceAssets(params), { wrapper: wrapperWith(newClient()) });

    await waitFor(() => expect(result.current.isSuccess).toBe(true), { timeout: 15000 });
    expect(mockedApi.get).toHaveBeenCalledWith('/assets/search', { params });
    expect(result.current.data).toMatchObject({ data: { assets: [{ id: 1 }] }, fromCache: false });
  });

  it('usePortfolio falls back to the saved copy offline', async () => {
    mockedApi.get.mockResolvedValueOnce({ data: { total_value: 5 } });
    const first = renderHook(() => usePortfolio(), { wrapper: wrapperWith(newClient()) });
    await waitFor(() => expect(first.result.current.data?.fromCache).toBe(false), { timeout: 15000 });

    mockedApi.get.mockRejectedValueOnce(new Error('Network Error'));
    const second = renderHook(() => usePortfolio(), { wrapper: wrapperWith(newClient()) });
    await waitFor(() => expect(second.result.current.data).toBeDefined(), { timeout: 15000 });
    expect(second.result.current.data).toMatchObject({ data: { total_value: 5 }, fromCache: true });
  });
});
