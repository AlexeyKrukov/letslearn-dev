import { useCallback, useEffect, useState } from 'react';
import { applyTheme, getAutomaticTheme, getNextThemeChange } from '../utils/theme';

export function useTheme() {
  const [theme, setTheme] = useState(() => getAutomaticTheme(new Date()));

  useEffect(() => {
    applyTheme(theme);
  }, [theme]);

  useEffect(() => {
    let timeoutId: number | undefined;
    let nextChangeAt = 0;

    const scheduleNextChange = () => {
      if (timeoutId !== undefined) {
        window.clearTimeout(timeoutId);
      }

      const now = new Date();
      nextChangeAt = getNextThemeChange(now).getTime();
      timeoutId = window.setTimeout(() => {
        setTheme(getAutomaticTheme(new Date()));
        scheduleNextChange();
      }, Math.max(nextChangeAt - now.getTime(), 0));
    };

    const handleVisibilityChange = () => {
      if (document.visibilityState !== 'visible') return;

      const now = new Date();
      if (now.getTime() >= nextChangeAt) {
        setTheme(getAutomaticTheme(now));
      }
      scheduleNextChange();
    };

    scheduleNextChange();
    document.addEventListener('visibilitychange', handleVisibilityChange);

    return () => {
      if (timeoutId !== undefined) {
        window.clearTimeout(timeoutId);
      }
      document.removeEventListener('visibilitychange', handleVisibilityChange);
    };
  }, []);

  const toggleTheme = useCallback(() => {
    setTheme((currentTheme) => (currentTheme === 'light' ? 'dark' : 'light'));
  }, []);

  return { theme, toggleTheme };
}
