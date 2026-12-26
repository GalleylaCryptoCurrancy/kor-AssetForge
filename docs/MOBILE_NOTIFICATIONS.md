# Mobile push notifications (#485)

## What's implemented

- `backend/models/device_token.go` - stores a device's push token + platform (`ios`/`android`) per user.
- `backend/migrations/sql/0043_add_device_tokens.up.sql` - the `device_tokens` table.
- `backend/services/notifications/push.go` - `RegisterDevice`, `UnregisterDevice`, and a `Send` hook that looks up a user's tokens.

## What's not implemented

`Send` does not call Firebase Cloud Messaging or APNs - it returns `ErrPushNotConfigured` once a user has at least one registered token. Wiring a real provider client needs:

- A Firebase project and `google-services.json` / `GoogleService-Info.plist`, provisioned outside this repo.
- The `react-native-push-notification` (or equivalent) native dependency in `mobile/`, plus permission-request and navigation-on-tap handling in `mobile/App.tsx`.
- A physical or simulator device to verify delivery on.

None of that can be done or verified in a coding-only session, so it's left as the explicit next step rather than stubbed out as if it worked. The settings toggle to enable/disable notifications, and the trigger points (asset transfer completed, listing sold, compliance approval required) calling `PushService.Send`, are also not wired up yet.
