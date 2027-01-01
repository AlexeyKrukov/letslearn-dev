import type { Role } from '../types/chat';

interface HeaderProps {
  role: Role;
  isLoading: boolean;
  onReset: () => void;
}

export function Header({ role, isLoading, onReset }: HeaderProps) {
  const isExaminer = role === 'examiner';

  return (
    <header className="header">
      <div>
        <span className={`badge ${isExaminer ? 'role-examiner' : 'role-teacher'}`}>
          {isExaminer ? '🧐 Экзаменатор' : '👨‍🏫 Учитель'}
        </span>
      </div>
      <button
        type="button"
        className="new-btn"
        onClick={onReset}
        disabled={isLoading}
      >
        + Новая тема
      </button>
    </header>
  );
}
