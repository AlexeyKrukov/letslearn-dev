export type Theme = 'light' | 'dark';

const LIGHT_THEME_HOUR = 8;
const DARK_THEME_HOUR = 20;

export function getAutomaticTheme(date: Date): Theme {
  const hour = date.getHours();
  return hour >= DARK_THEME_HOUR || hour < LIGHT_THEME_HOUR ? 'dark' : 'light';
}

export function getNextThemeChange(date: Date): Date {
  const nextChange = new Date(date);
  nextChange.setMinutes(0, 0, 0);

  const hour = date.getHours();
  if (hour < LIGHT_THEME_HOUR) {
    nextChange.setHours(LIGHT_THEME_HOUR);
  } else if (hour < DARK_THEME_HOUR) {
    nextChange.setHours(DARK_THEME_HOUR);
  } else {
    nextChange.setDate(nextChange.getDate() + 1);
    nextChange.setHours(LIGHT_THEME_HOUR);
  }

  return nextChange;
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme;
  document.documentElement.style.colorScheme = theme;
}
