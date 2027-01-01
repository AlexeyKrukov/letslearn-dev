export type Role = 'teacher' | 'examiner';

export interface Message {
  id: string;
  sender: 'user' | 'bot';
  text: string;
  isError?: boolean;
}

export interface AskRequest {
  prompt?: string;
  reset?: boolean;
}

export interface AskResponse {
  reply?: string;
  role: Role;
  error?: string;
}
