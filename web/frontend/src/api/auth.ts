import client from './client';

export interface LoginResponse {
  token: string;
  user: { id: string; username: string };
  last_login?: { ip: string; logged_at: string };
}

export interface LoginHistoryItem {
  id: number;
  user_id: string;
  ip: string;
  user_agent: string;
  success: boolean;
  logged_at: string;
}

export interface ChangePasswordResponse {
  message: string;
  /** Replacement token that keeps this session alive after the rotation. */
  token?: string;
  /** Set when the server could not mint one and the user must sign in again. */
  reauth_required?: boolean;
}

export const authApi = {
  register: (username: string, password: string) =>
    client.post('/auth/register', { username, password }, { skipAuthRedirect: true }),

  login: (username: string, password: string) =>
    client.post<LoginResponse>('/auth/login', { username, password }, { skipAuthRedirect: true }),

  me: (signal?: AbortSignal) => client.get('/auth/me', { signal, timeout: 3000 }),

  getLoginHistory: (limit = 20, offset = 0, signal?: AbortSignal) =>
    client.get<{ records: LoginHistoryItem[]; total: number }>('/auth/login-history', { params: { limit, offset }, signal }),

  // skipAuthRedirect: a rejected current password must surface as a form error,
  // never as a forced sign-out.
  changePassword: (current_password: string, new_password: string) =>
    client.post<ChangePasswordResponse>('/auth/password', { current_password, new_password },
      { skipAuthRedirect: true }),
};
