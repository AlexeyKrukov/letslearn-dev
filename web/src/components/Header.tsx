import type { Role } from '../types/chat';
import type { Theme } from '../utils/theme';

interface HeaderProps {
  role: Role;
  theme: Theme;
  isLoading: boolean;
  onReset: () => void;
  onToggleTheme: () => void;
  onLogout: () => void;
}

export function Header({ role, theme, isLoading, onReset, onToggleTheme, onLogout }: HeaderProps) {
  const isExaminer = role === 'examiner';
  const isDark = theme === 'dark';

  return (
    <header className="header">
      <div>
        <span className={`badge ${isExaminer ? 'role-examiner' : 'role-teacher'}`}>
          {isExaminer ? '🧐 Экзаменатор' : '👨‍🏫 Учитель'}
        </span>
      </div>
      <div className="header-actions">
        <button
          type="button"
          className="theme-toggle"
          role="switch"
          aria-checked={isDark}
          aria-label="Тёмная тема"
          onClick={onToggleTheme}
        >
          <span className="theme-toggle-track" aria-hidden="true">
            <span className="theme-toggle-thumb" />
          </span>
          <span className="theme-toggle-label">{isDark ? 'Тёмная' : 'Светлая'}</span>
        </button>
        <button type="button" className="new-btn" onClick={onReset} disabled={isLoading}>
          + Новая тема
        </button>
        <button type="button" className="new-btn" onClick={onLogout} disabled={isLoading}>
          Выйти
        </button>
      </div>
    </header>
  );
}
