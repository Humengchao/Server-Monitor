import { create } from 'zustand';

interface AuthState {
  token: string | null;
  expired: false | 'prompt' | 'redirect';
  needsSessionCheck: boolean;
  expire: () => void;
  continueToLogin: () => void;
  user: { id: string; username: string } | null;
  setAuth: (token: string, user: { id: string; username: string }) => void;
  logout: () => void;
}

// Corrupted localStorage must not crash the whole app at module load time.
function readStoredUser(): AuthState['user'] {
  try {
    return JSON.parse(localStorage.getItem('user') || 'null');
  } catch {
    return null;
  }
}

export const useAuthStore = create<AuthState>((set, get) => {
  const token = localStorage.getItem('token');
  const clearSession = (expired: AuthState['expired']) => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    set({ token: null, user: null, expired, needsSessionCheck: false });
  };
  return {
    token,
    expired: false,
    needsSessionCheck: !!token,
    user: readStoredUser(),
    expire: () => clearSession(get().needsSessionCheck ? 'redirect' : 'prompt'),
    continueToLogin: () => set({ expired: 'redirect' }),
    setAuth: (token, user) => {
      localStorage.setItem('token', token);
      localStorage.setItem('user', JSON.stringify(user));
      set({ token, user, expired: false, needsSessionCheck: false });
    },
    logout: () => clearSession(false),
  };
});
