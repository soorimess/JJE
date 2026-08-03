export interface LoginRequest {
  email: string;
  password: string;
}

export interface LdapLoginRequest {
  username: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  name: string;
}

export interface AuthResponse {
  user_id: string;
  token: string;
}
