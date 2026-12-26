import { useEffect, useRef, useState } from 'react';
import NetInfo, { NetInfoState } from '@react-native-community/netinfo';
import { useQueryClient } from 'react-query';
import api from '../services/api';
import { flushQueue, FlushResult } from '../services/storage';

export function isOfflineState(state: NetInfoState): boolean {
  return state.isConnected === false || state.isInternetReachable === false;
}

// Tracks connectivity. When the device comes back online, queued writes are
// replayed and cached queries refetched so the screens show server data again.
export function useOffline(onSynced?: (result: FlushResult) => void) {
  const [isOffline, setIsOffline] = useState(false);
  const wasOffline = useRef(false);
  const queryClient = useQueryClient();

  useEffect(() => {
    return NetInfo.addEventListener((state) => {
      const offline = isOfflineState(state);
      setIsOffline(offline);
      if (wasOffline.current && !offline) {
        flushQueue((w) => api.request({ method: w.method, url: w.url, data: w.data }))
          .then((result) => {
            queryClient.invalidateQueries();
            onSynced?.(result);
          })
          .catch(() => undefined);
      }
      wasOffline.current = offline;
    });
  }, [queryClient, onSynced]);

  return { isOffline };
}
