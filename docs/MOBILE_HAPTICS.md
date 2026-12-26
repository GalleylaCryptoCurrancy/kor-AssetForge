# Mobile haptic feedback

The mobile app uses `react-native-haptic-feedback` through `useHaptics`.

| Interaction | Pattern |
| --- | --- |
| Button press / list selection | `selection` or `impactLight` |
| Successful transfer or trade | `notificationSuccess` |
| Validation or API failure | `notificationError` |
| Unsupported scanned content | `notificationWarning` |

Android fallback vibration is enabled, but Android system haptic settings are
honored (`ignoreAndroidSystemSettings: false`). The app does not override the
user's system vibration or haptic-accessibility settings.

Physical-device validation is required for iOS and Android after native
dependencies are linked.
