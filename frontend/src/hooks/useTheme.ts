'use client';

import { useTheme as useNextTheme } from 'next-themes';

export function useTheme() {
  const { theme, resolvedTheme, setTheme, systemTheme } = useNextTheme();

  const toggleTheme = () => {
    const current = resolvedTheme ?? theme;
    setTheme(current === 'dark' ? 'light' : 'dark');
  };

  return {
    theme: theme ?? 'system',
    resolvedTheme: (resolvedTheme ?? 'light') as 'light' | 'dark',
    systemTheme,
    setTheme,
    toggleTheme,
    isDark: (resolvedTheme ?? theme) === 'dark',
  };
}
