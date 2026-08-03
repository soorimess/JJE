import axios from 'axios';

const TOKEN_KEY = 'jje_token';

function getApiUrl(): string {
  return window.__env?.apiUrl || '/api';
}

const api = axios.create({
  baseURL: getApiUrl(),
});

api.interceptors.request.use((config) => {
  const url = config.url || '';
  const isAuthEndpoint = url.includes('auth/login') || url.includes('auth/register');

  if (!isAuthEndpoint) {
    const token = localStorage.getItem(TOKEN_KEY);
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem(TOKEN_KEY);
      localStorage.removeItem('jje_user_id');
      window.location.href = '/auth/login';
    }
    return Promise.reject(error);
  },
);

export default api;
