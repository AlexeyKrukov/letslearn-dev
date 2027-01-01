import { useState } from 'react';
import { askTutor } from './api/tutorApi';
import { ChatInput } from './components/ChatInput';
import { Header } from './components/Header';
import { MessageList } from './components/MessageList';
import { createId } from './utils';
import { useTheme } from './hooks/useTheme';
import type { Message, Role } from './types/chat';
import './App.css';

const INITIAL_MESSAGE: Message = {
  id: 'welcome',
  sender: 'bot',
  text: 'Привет! Я твой Учитель. Назови тему — разберем её, а когда скажешь «Я всё понял», я передам тебя Экзаменатору!',
};

export function App() {
  const [role, setRole] = useState<Role>('teacher');
  const [messages, setMessages] = useState<Message[]>([INITIAL_MESSAGE]);
  const [isLoading, setIsLoading] = useState(false);
  const { theme, toggleTheme } = useTheme();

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
      if (data.role) {
        setRole(data.role);
      }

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

  return (
    <div className="app-layout">
      <Header
        role={role}
        theme={theme}
        isLoading={isLoading}
        onReset={handleReset}
        onToggleTheme={toggleTheme}
      />
      <MessageList messages={messages} isLoading={isLoading} />
      <ChatInput isLoading={isLoading} onSend={handleSend} />
    </div>
  );
}

export default App;
