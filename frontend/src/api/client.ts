import axios from 'axios';

export const apiClient = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Optional bearer token (build-time) so a protected backend stays reachable.
const apiToken = import.meta.env.VITE_API_TOKEN as string | undefined;
if (apiToken) {
  apiClient.defaults.headers.common.Authorization = `Bearer ${apiToken}`;
}

apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    console.error('API Error:', error.response?.data || error.message);
    return Promise.reject(error);
  }
);
