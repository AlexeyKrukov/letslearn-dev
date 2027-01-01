import { useEffect, useRef } from 'react';
import type { Message } from '../types/chat';

interface MessageListProps {
  messages: Message[];
  isLoading: boolean;
}

export function MessageList({ messages, isLoading }: MessageListProps) {
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, isLoading]);

  return (
    <div className="chat">
      {messages.map((msg) => (
        <div
          key={msg.id}
          className={`msg ${msg.sender} ${msg.isError ? 'msg-error' : ''}`}
        >
          {msg.text}
        </div>
      ))}

      {isLoading && <div className="msg bot thinking">Думаю...</div>}

      <div ref={bottomRef} />
    </div>
  );
}
