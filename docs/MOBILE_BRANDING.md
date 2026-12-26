# Mobile Branding

The mobile application uses a branded launch screen while React Native initializes.

## Android

The launch background is defined in `mobile/android/app/src/main/res/drawable/splash_screen.xml`.
Brand colors are in `mobile/android/app/src/main/res/values/colors.xml`; `AppTheme` uses the splash
drawable in `styles.xml`.

## iOS

`mobile/ios/AssetForge/LaunchScreen.storyboard` is the launch storyboard. Keep the storyboard and native
project launch-screen setting aligned with `Info.plist` (`UILaunchStoryboardName = LaunchScreen`).

## Runtime lifecycle

The app initializes biometrics and validates the existing session, then calls
`SplashScreen.hide()` in `mobile/src/App.tsx`. Native splash configuration should remain visually
consistent with the in-app colors (`#F5F8FB` background and `#0E1A2E` brand navy).

## Assets

When the final logo artwork is available, replace the text-only launch treatment with a vector or
platform-appropriate image asset. The production logo should have safe margins and be supplied as
@2x/@3x iOS assets and appropriate Android density resources.
