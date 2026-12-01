import type { ReactNode } from 'react';

export interface ChatMessage {
  id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  createdAt?: string;
  pending?: boolean;
}

export interface ChatCharacter {
  name: string;
  initials: string;
  status?: string;
  avatar?: string;
}

export interface ChatShellProps {
  messages: ChatMessage[];
  character: ChatCharacter;
  onSend: (text: string) => void;
  isStreaming?: boolean;
  suggestions?: string[];
  placeholder?: string;
  disclaimer?: string;
  className?: string;
  compact?: boolean;
  headerAction?: ReactNode;
}
