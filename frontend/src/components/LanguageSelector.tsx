"use client";

import React, { useTransition } from 'react';
import { useLocale } from 'next-intl';
import { setLocale } from '@/actions/locale';

const LanguageSelector: React.FC = () => {
  const locale = useLocale();
  const [isPending, startTransition] = useTransition();

  const languages = [
    { code: 'en', name: 'English' },
    { code: 'es', name: 'Español' },
    { code: 'fr', name: 'Français' },
    { code: 'zh', name: '中文' },
  ];

  const handleLanguageChange = (languageCode: string) => {
    startTransition(async () => {
      await setLocale(languageCode);
    });
  };

  return (
    <div className="language-selector">
      <label htmlFor="language-select" className="sr-only">
        Language
      </label>
      <select
        id="language-select"
        value={locale}
        disabled={isPending}
        onChange={(e) => handleLanguageChange(e.target.value)}
        aria-label="Select language"
        className="h-9 rounded-md border border-input bg-background px-2 text-sm text-foreground transition-colors hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-60"
      >
        {languages.map((lang) => (
          <option key={lang.code} value={lang.code}>
            {lang.name}
          </option>
        ))}
      </select>
    </div>
  );
};

export default LanguageSelector;
