export const PWA_CACHE_VERSION = 'v1';
export const PWA_CACHE_NAMES = {
  precache: `kor-precache-${PWA_CACHE_VERSION}`,
  runtime: `kor-runtime-${PWA_CACHE_VERSION}`,
} as const;

export function isPwaSupported(): boolean {
  return typeof window !== 'undefined' && 'serviceWorker' in navigator;
}

export function isStandaloneMode(): boolean {
  if (typeof window === 'undefined') return false;
  return (
    window.matchMedia('(display-mode: standalone)').matches ||
    (navigator as Navigator & { standalone?: boolean }).standalone === true
  );
}

export async function registerServiceWorker(): Promise<ServiceWorkerRegistration | null> {
  if (!isPwaSupported()) return null;
  if (process.env.NODE_ENV !== 'production') return null;
  try {
    return await navigator.serviceWorker.register('/sw.js', { scope: '/', updateViaCache: 'none' });
  } catch (error) {
    console.warn('Service worker registration failed:', error);
    return null;
  }
}

export async function clearRuntimeCaches(): Promise<void> {
  if (typeof caches === 'undefined') return;
  const keys = await caches.keys();
  await Promise.all(
    keys
      .filter((key) => key.startsWith('kor-') && !Object.values(PWA_CACHE_NAMES).includes(key as never))
      .map((key) => caches.delete(key)),
  );
}

export async function getServiceWorkerVersion(): Promise<string | null> {
  if (!isPwaSupported() || !navigator.serviceWorker.controller) return null;
  return new Promise((resolve) => {
    const channel = new MessageChannel();
    const timeout = setTimeout(() => resolve(null), 1000);
    channel.port1.onmessage = (event) => {
      clearTimeout(timeout);
      resolve((event.data?.version as string) ?? null);
    };
    navigator.serviceWorker.controller?.postMessage({ type: 'GET_VERSION' }, [channel.port2]);
  });
}
