
import { useCallback, useEffect, useMemo, useState } from 'react';
import ReactNativeBiometrics from 'react-native-biometrics';

// Core of #491 (Face ID / Touch ID / fingerprint gate): availability check
// plus authenticate() with allowDeviceCredentials as the PIN/passcode
// fallback. Already wired into App.tsx and WalletScreen.tsx for wallet-op
// gating. Not covered here: an explicit settings enable/disable toggle and
// persisting that preference in secure storage (acceptance criteria still
// open), and physical-device verification (can't be done from this
// environment).

interface BiometricsHook {
  isBiometricAvailable: boolean;
  isLoading: boolean;
  authenticate: () => Promise<boolean>;
  initBiometrics: () => Promise<void>;
}

export const useBiometrics = (): BiometricsHook => {
  const [isBiometricAvailable, setIsBiometricAvailable] = useState(false);
  const [isLoading, setIsLoading] = useState(false);

  const biometrics = useMemo(
    () => new ReactNativeBiometrics({ allowDeviceCredentials: true }),
    [],
  );

  const initBiometrics = useCallback(async (): Promise<void> => {
    try {
      const { available } = await biometrics.isSensorAvailable();
      setIsBiometricAvailable(available);
    } catch {
      setIsBiometricAvailable(false);
    }
  }, [biometrics]);

  const authenticate = useCallback(async (): Promise<boolean> => {
    setIsLoading(true);

    try {
      const { success } = await biometrics.simplePrompt({
        promptMessage: 'Authenticate to continue',
        fallbackPromptMessage: 'Use biometric or passcode',
      });

      return success;
    } catch {
      return false;
    } finally {
      setIsLoading(false);
    }
  }, [biometrics]);

  useEffect(() => {
    void initBiometrics();
  }, [initBiometrics]);

  return {
    isBiometricAvailable,
    isLoading,
    authenticate,
    initBiometrics,
  };
};
