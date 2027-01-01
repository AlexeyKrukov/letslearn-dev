import type { AskRequest, AskResponse } from '../types/chat';

export async function askTutor(payload: AskRequest): Promise<AskResponse> {
  const res = await fetch('/api/ask', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });

  if (!res.ok) {
    throw new Error(`HTTP ошибка: ${res.status}`);
  }

  return res.json();
}
