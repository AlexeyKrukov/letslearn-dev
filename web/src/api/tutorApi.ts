import type { AskRequest, AskResponse } from '../types/chat';

export class UnauthorizedError extends Error {
  constructor() {
    super('Сессия истекла. Войдите снова.');
    this.name = 'UnauthorizedError';
  }
}

export async function askTutor(payload: AskRequest): Promise<AskResponse> {
  const res = await fetch('/api/ask', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });

  if (res.status === 401) {
    throw new UnauthorizedError();
  }
  if (!res.ok) {
    throw new Error(`HTTP ошибка: ${res.status}`);
  }
  return res.json();
}
