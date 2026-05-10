import axios from 'axios';
import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { UserInfo } from '../api/user';
import { login as loginApi, register as registerApi, logout as logoutApi, getUserInfo } from '../api/user';

interface UserState {
  user: UserInfo | null;
  accessToken: string | null;
  refreshToken: string | null;
  isAuthenticated: boolean;
  loading: boolean;
  error: string | null;
  
  // 登录方法
  login: (account: string, password: string, remember?: boolean) => Promise<void>;
  // 注册方法
  register: (username: string, email: string, password: string, confirm_password: string) => Promise<void>;
  // 退出登录
  logout: () => Promise<void>;
  // 获取用户信息
  fetchUserInfo: () => Promise<void>;
  // 设置用户信息
  setUser: (user: UserInfo) => void;
  // 清除错误
  clearError: () => void;
}

export const useUserStore = create<UserState>()(
  persist(
    (set, get) => ({
      user: null,
      accessToken: null,
      refreshToken: null,
      isAuthenticated: false,
      loading: false,
      error: null,

      login: async (account: string, password: string, remember = false) => {
        set({ loading: true, error: null });
        try {
          const res = await loginApi({ account, password, remember });
          set({
            accessToken: res.access_token,
            refreshToken: res.refresh_token,
            user: res.user as unknown as UserInfo,
            isAuthenticated: true,
            loading: false,
          });
          localStorage.setItem('access_token', res.access_token);
          localStorage.setItem('refresh_token', res.refresh_token);
        } catch (error) {
          const errorMsg = axios.isAxiosError(error) ? error.response?.data?.msg || error.message : '登录失败，请检查账号密码是否正确';
          set({
            error: errorMsg,
            loading: false,
          });
          throw error;
        }
      },

      register: async (username: string, email: string, password: string, confirm_password: string) => {
        set({ loading: true, error: null });
        try {
          const res = await registerApi({ username, email, password, confirm_password });
          set({
            accessToken: res.access_token,
            refreshToken: res.refresh_token,
            user: res.user as unknown as UserInfo,
            isAuthenticated: true,
            loading: false,
          });
          localStorage.setItem('access_token', res.access_token);
          localStorage.setItem('refresh_token', res.refresh_token);
        } catch (error) {
          const errorMsg = axios.isAxiosError(error) ? error.response?.data?.msg || error.message : '注册失败，请检查输入信息是否正确';
          set({
            error: errorMsg,
            loading: false,
          });
          throw error;
        }
      },

      logout: async () => {
        try {
          await logoutApi();
        } catch (_error) {
          console.error('退出登录接口调用失败', _error);
        } finally {
          set({
            user: null,
            accessToken: null,
            refreshToken: null,
            isAuthenticated: false,
          });
          localStorage.removeItem('access_token');
          localStorage.removeItem('refresh_token');
        }
      },

      fetchUserInfo: async () => {
        if (!get().accessToken) return;
        set({ loading: true });
        try {
          const user = await getUserInfo();
          set({ user, loading: false });
        } catch {
          set({ loading: false });
          // 如果获取用户信息失败，说明token失效，退出登录
          get().logout();
        }
      },

      setUser: (user) => {
        set({ user });
      },

      clearError: () => {
        set({ error: null });
      }
    }),
    {
      name: 'user-storage', // 存储到localStorage的key
      partialize: (state) => ({
        // 只持久化需要的字段
        user: state.user,
        accessToken: state.accessToken,
        refreshToken: state.refreshToken,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )
);
