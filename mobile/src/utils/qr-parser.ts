export type QRPayload =
  | { type: 'asset'; id: string }
  | { type: 'wallet'; address: string }
  | { type: 'unknown'; value: string };

export function parseQRPayload(value: string): QRPayload {
  const trimmed = value.trim();
  const assetMatch =
    /^assetforge:\/\/asset\/([^/?#]+)$/i.exec(trimmed) ||
    /^assetforge:asset:([A-Za-z0-9_-]+)$/i.exec(trimmed);

  if (assetMatch) {
    return { type: 'asset', id: decodeURIComponent(assetMatch[1]) };
  }

  const walletMatch = /^assetforge:\/\/wallet\/([^/?#]+)$/i.exec(trimmed);
  if (walletMatch) {
    return {
      type: 'wallet',
      address: decodeURIComponent(walletMatch[1]),
    };
  }

  if (/^(G[A-Z2-7]{55}|C[A-Z2-7]{55})$/.test(trimmed)) {
    return { type: 'wallet', address: trimmed };
  }

  return { type: 'unknown', value: trimmed };
}
