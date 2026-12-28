export type Priority = "low" | "medium" | "high";

export interface User {
  id: string;
  email: string;
  role: string;
  created_at: string;
}

export interface Task {
  id: string;
  user_id: string;
  client_id: string;
  title: string;
  body: string;
  completed: boolean;
  priority: Priority;
  due_date: string | null;
  tags: string[];
  created_at: string;
  updated_at: string;
}

export interface Note {
  id: string;
  user_id: string;
  client_id: string;
  title: string;
  content: string;
  pinned: boolean;
  tags: string[];
  created_at: string;
  updated_at: string;
}

export interface APIKey {
  id: string;
  user_id: string;
  name: string;
  prefix: string;
  created_at: string;
  revoked_at?: string | null;
  last_used_at?: string | null;
}

export interface OutboxItem {
  id: string;
  method: string;
  path: string;
  body: unknown;
  created_at: number;
  status: "pending" | "failed";
  error?: string;
}

export interface ApiError {
  error: { code: string; message: string };
}
