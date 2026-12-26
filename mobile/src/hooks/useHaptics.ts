import { triggerHaptic, HapticFeedbackType } from '../utils/haptics';

export function useHaptics() {
  return {
    trigger: (type: HapticFeedbackType) => triggerHaptic(type),
  };
}
