import { useState } from 'react';
import { askTutor, UnauthorizedError } from '../api/tutorApi';
import { useAuth } from '../auth/useAuth';
import { ChatInput } from '../components/ChatInput';
import { Header } from '../components/Header';
import { MessageList } from '../components/MessageList';
import { createId } from '../utils';
import type { Message, Role } from '../types/chat';
import type { Theme } from '../utils/theme';

const INITIAL_MESSAGE: Message = {
  id: 'welcome',
  sender: 'bot',
  text: 'Привет! Я твой Учитель. Назови тему — разберем её, а когда скажешь «Я всё понял», я передам тебя Экзаменатору!',
};

interface ChatPageProps {
  theme: Theme;
  onToggleTheme: () => void;
}

export function ChatPage({ theme, onToggleTheme }: ChatPageProps) {
  const { clearUser, logout } = useAuth();
  const [role, setRole] = useState<Role>('teacher');
  const [messages, setMessages] = useState<Message[]>([INITIAL_MESSAGE]);
  const [isLoading, setIsLoading] = useState(false);

  const handleReset = async () => {
    if (isLoading) return;
    setIsLoading(true);
    try {
      const data = await askTutor({ reset: true });
      setRole(data.role || 'teacher');
      setMessages([
        {
          id: createId(),
          sender: 'bot',
          text: data.reply || 'Новая сессия начата.',
        },
      ]);
    } catch (err) {
      if (err instanceof UnauthorizedError) {
        clearUser();
        return;
      }
      const msg = err instanceof Error ? err.message : 'Неизвестная ошибка';
      setMessages((prev) => [
        ...prev,
        { id: createId(), sender: 'bot', text: `Ошибка сброса: ${msg}`, isError: true },
      ]);
    } finally {
      setIsLoading(false);
    }
  };

  const handleSend = async (text: string) => {
    const userMsg: Message = {
      id: createId(),
      sender: 'user',
      text,
    };
    setMessages((prev) => [...prev, userMsg]);
    setIsLoading(true);

    try {
      const data = await askTutor({ prompt: text });
      if (data.role) setRole(data.role);
      setMessages((prev) => [
        ...prev,
        {
          id: createId(),
          sender: 'bot',
          text: data.reply || data.error || 'Пустой ответ',
          isError: Boolean(data.error),
        },
      ]);
    } catch (err) {
      if (err instanceof UnauthorizedError) {
        clearUser();
        return;
      }
      const msg = err instanceof Error ? err.message : 'Неизвестная ошибка';
      setMessages((prev) => [
        ...prev,
        {
          id: createId(),
          sender: 'bot',
          text: `Ошибка соединения: ${msg}`,
          isError: true,
        },
      ]);
    } finally {
      setIsLoading(false);
    }
  };

  const handleLogout = async () => {
    if (isLoading) return;
    setIsLoading(true);
    try {
      await logout();
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Неизвестная ошибка';
      setMessages((prev) => [
        ...prev,
        { id: createId(), sender: 'bot', text: `Ошибка выхода: ${msg}`, isError: true },
      ]);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="app-layout">
      <Header
        role={role}
        theme={theme}
        isLoading={isLoading}
        onReset={handleReset}
        onToggleTheme={onToggleTheme}
        onLogout={handleLogout}
      />
      <MessageList messages={messages} isLoading={isLoading} />
      <ChatInput isLoading={isLoading} onSend={handleSend} />
    </div>
  );
}
