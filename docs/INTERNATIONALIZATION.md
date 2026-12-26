# Internationalization (i18n)

kor-AssetForge uses [`next-intl`](https://next-intl-docs.vercel.app/) with the Next.js App Router.

## Supported locales
- `en` - English (default)
- `es` - Spanish
- `fr` - French
- `zh` - Chinese (Simplified)

## How it works
- **Config:** `frontend/src/i18n/i18n.ts` loads messages for the active locale.
- **Locale resolution:** cookie `NEXT_LOCALE` (persisted for 1 year). On first visit (no cookie), `frontend/src/middleware.ts` detects the browser language from the `Accept-Language` header, persists it, and the request renders with that locale.
- **Provider:** `frontend/src/app/layout.tsx` wraps the app in `NextIntlClientProvider` and sets `<html lang={locale}>`.
- **Messages:** `frontend/src/i18n/locales/{en,es,fr,zh}.json` (source of truth). Mirror copies exist in `frontend/messages/` for compatibility with tooling that expects that location.
- **Language switcher:** `frontend/src/components/LanguageSelector.tsx` (rendered in the header). It persists the selection via the `setLocale` server action (`frontend/src/actions/locale.ts`) and re-renders in the same round trip.

## Using translations in components
Server/client components:
```tsx
import { useTranslations } from 'next-intl';

export function Example() {
  const t = useTranslations('common');
  return <span>{t('loading')}</span>;
}
```

Locale-aware formatting (dates/numbers/currency) is available via `frontend/src/i18n/localization.ts` (`useLocalization`).

## Adding a new language
1. Add the locale code to `locales` in `frontend/src/i18n/i18n.ts` (and to the `LOCALES` list in `frontend/src/middleware.ts`).
2. Create `frontend/src/i18n/locales/<code>.json` by copying `en.json` and translating values (keep keys identical).
3. Copy the file to `frontend/messages/<code>.json` to keep the mirror in sync.
4. Add the language to the `languages` array in `frontend/src/components/LanguageSelector.tsx`.
5. (Optional) Update any locale-specific formatting in `frontend/src/i18n/localization.ts`.

## URL / routing note
This project uses cookie-based locale persistence (no `/en` URL prefix) to avoid a breaking route restructure. For compatibility, `middleware.ts` also accepts legacy `/<locale>/...` paths, sets the locale cookie, and redirects to the non-prefixed path.

## Verifying
```bash
cd frontend
npm run build
```
Then switch languages via the header selector and confirm the cookie `NEXT_LOCALE` and `<html lang>` update.
