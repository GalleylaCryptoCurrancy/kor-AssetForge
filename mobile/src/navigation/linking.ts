import type { LinkingOptions } from '@react-navigation/native';

export const APP_SCHEME = 'assetforge';
export const UNIVERSAL_LINK_HOST = 'assetforge.com';

export const DEEP_LINK_PREFIXES = [
  `${APP_SCHEME}://`,
  `https://${UNIVERSAL_LINK_HOST}`,
  `https://www.${UNIVERSAL_LINK_HOST}`,
];

/**
 * Supported deep link URL patterns:
 *
 *   assetforge://asset/123          -> Asset detail
 *   assetforge://marketplace        -> Marketplace list
 *   assetforge://trade/123          -> Trade screen for an asset
 *   assetforge://portfolio          -> Portfolio
 *   assetforge://wallet             -> Wallet
 *   assetforge://profile            -> Profile
 *   assetforge://qr            -> QR scanner
 *   assetforge://login              -> Login
 *   assetforge://register           -> Register
 *
 * The same paths work under https://assetforge.com (Universal Links / App Links).
 */
export const DEEP_LINK_PATTERNS = [
  'assetforge://asset/:assetId',
  'assetforge://marketplace',
  'assetforge://trade/:assetId?',
  'assetforge://portfolio',
  'assetforge://wallet',
  'assetforge://profile',
  'assetforge://qr',
  'assetforge://login',
  'assetforge://register',
];

export const linking: LinkingOptions<Record<string, object>> = {
  prefixes: DEEP_LINK_PREFIXES,
  config: {
    screens: {
      Browse: {
        screens: {
          BrowseList: {
            path: 'marketplace',
          },
          Detail: {
            path: 'asset/:assetId',
          },
        },
      },
      Trade: {
        path: 'trade/:assetId?',
      },
      Portfolio: {
        path: 'portfolio',
      },
      Wallet: {
        path: 'wallet',
      },
      Profile: {
        path: 'profile',
      },
      QR: {
        path: 'qr',
      },
      Login: {
        path: 'login',
      },
      Register: {
        path: 'register',
      },
    },
  },
};
