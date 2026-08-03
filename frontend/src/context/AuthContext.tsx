import { createContext, useContext, useState, useCallback, type ReactNode } from 'react';
import { authService } from '../services/auth.service';
import type { LoginRequest, LdapLoginRequest, RegisterRequest } from '../types/user';

interface AuthContextType {
  isLoggedIn: boolean;
  login: (req: LoginRequest) => Promise<void>;
  ldapLogin: (req: LdapLoginRequest) => Promise<void>;
  register: (req: RegisterRequest) => Promise<void>;
  logout: () => void;
}

const AuthContext = createContext<AuthContextType | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [isLoggedIn, setIsLoggedIn] = useState(() => authService.isLoggedIn());

  const login = useCallback(async (req: LoginRequest) => {
    await authService.login(req);
    setIsLoggedIn(true);
  }, []);

  const ldapLogin = useCallback(async (req: LdapLoginRequest) => {
    await authService.ldapLogin(req);
    setIsLoggedIn(true);
  }, []);

  const register = useCallback(async (req: RegisterRequest) => {
    await authService.register(req);
    setIsLoggedIn(true);
  }, []);

  const logout = useCallback(() => {
    authService.logout();
    setIsLoggedIn(false);
  }, []);

  return (
    <AuthContext.Provider value={{ isLoggedIn, login, ldapLogin, register, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within AuthProvider');
  return ctx;
}
