import api from './api';
import type { LoginRequest, LdapLoginRequest, RegisterRequest, AuthResponse } from '../types/user';

const TOKEN_KEY = 'jje_token';
const USER_ID_KEY = 'jje_user_id';

export const authService = {
  async login(req: LoginRequest): Promise<AuthResponse> {
    const { data } = await api.post<AuthResponse>('/auth/login', req);
    storeAuth(data);
    return data;
  },

  async ldapLogin(req: LdapLoginRequest): Promise<AuthResponse> {
    const { data } = await api.post<AuthResponse>('/auth/ldap-login', req);
    storeAuth(data);
    return data;
  },

  async register(req: RegisterRequest): Promise<AuthResponse> {
    const { data } = await api.post<AuthResponse>('/auth/register', req);
    storeAuth(data);
    return data;
  },

  logout(): void {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_ID_KEY);
  },

  getToken(): string | null {
    return localStorage.getItem(TOKEN_KEY);
  },

  isLoggedIn(): boolean {
    return !!localStorage.getItem(TOKEN_KEY);
  },

  getUserId(): string | null {
    return localStorage.getItem(USER_ID_KEY);
  },
};

function storeAuth(res: AuthResponse): void {
  localStorage.setItem(TOKEN_KEY, res.token);
  localStorage.setItem(USER_ID_KEY, res.user_id);
}
