import request from '../utils/request';

// 注册请求参数类型
export interface RegisterParams {
  username: string;
  email: string;
  password: string;
  confirm_password: string;
}

// 登录请求参数类型
export interface LoginParams {
  account: string; // 用户名或邮箱
  password: string;
  remember?: boolean;
}

// 登录/注册响应类型
export interface AuthResponse {
  access_token: string;
  refresh_token: string;
  user: {
    id: number;
    username: string;
    email: string;
    avatar: string;
    role: string;
    is_verified: boolean;
  };
}

// 用户信息类型
export interface UserInfo {
  id: number;
  username: string;
  email: string;
  avatar: string;
  bio: string;
  role: string;
  is_verified: boolean;
  created_at: string;
  repo_count: number;
}

// 注册接口
export const register = (params: RegisterParams): Promise<AuthResponse> => {
  return request.post('/v1/user/register', params);
};

// 登录接口
export const login = (params: LoginParams): Promise<AuthResponse> => {
  return request.post('/v1/user/login', params);
};

// 刷新token接口
export const refreshToken = (refresh_token: string): Promise<{ access_token: string; refresh_token: string }> => {
  return request.post('/v1/user/refresh_token', { refresh_token });
};

// 退出登录接口
export const logout = (): Promise<void> => {
  return request.post('/v1/user/logout');
};

// 获取用户信息接口
export const getUserInfo = (): Promise<UserInfo> => {
  return request.get('/user/profile');
};

// 修改用户信息接口
export const updateUserInfo = (params: Partial<Pick<UserInfo, 'username' | 'avatar' | 'bio'>>): Promise<UserInfo> => {
  return request.put('/user/profile', params);
};

// 发送邮箱验证码接口
export const sendVerifyCode = (params: { email: string }): Promise<{ verify_code: string; expires_in: number }> => {
  return request.post('/user/send-verify-code', params);
};

// 验证邮箱接口
export const verifyEmail = (params: { email: string; code: string }): Promise<{ message: string }> => {
  return request.post('/user/verify-email', params);
};

// 修改密码接口
export const changePassword = (params: { old_password: string; new_password: string }): Promise<{ message: string }> => {
  return request.post('/user/change-password', params);
};
