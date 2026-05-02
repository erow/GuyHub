import { useState, useEffect } from 'react';
import axios from 'axios';
import { useUserStore } from '../store/userStore';
import { getUserInfo, updateUserInfo, sendVerifyCode, verifyEmail, changePassword } from '../api/user';

const Profile = () => {
  const { user, setUser } = useUserStore();
  const [activeTab, setActiveTab] = useState<'profile' | 'security' | 'email'>('profile');
  
  // 个人信息表单
  const [profileForm, setProfileForm] = useState({
    username: '',
    avatar: '',
    bio: '',
  });
  
  // 修改密码表单
  const [passwordForm, setPasswordForm] = useState({
    old_password: '',
    new_password: '',
    confirm_password: '',
  });
  
  // 邮箱验证表单
  const [emailForm, setEmailForm] = useState({
    email: '',
    code: '',
  });
  
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);
  
  // 加载用户信息
  useEffect(() => {
    const fetchUserInfo = async () => {
      try {
        const res = await getUserInfo();
        setUser(res);
        setProfileForm({
          username: res.username,
          avatar: res.avatar || '',
          bio: res.bio || '',
        });
      } catch (err) {
        const errorMsg = axios.isAxiosError(err) ? err.response?.data?.msg : '获取用户信息失败';
        setMessage({ type: 'error', text: errorMsg || '获取用户信息失败' });
      }
    };
    
    fetchUserInfo();
  }, [setUser]);
  
  // 提交个人信息修改
  const handleUpdateProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setMessage(null);
    
    try {
      const res = await updateUserInfo(profileForm);
      setUser(res);
      setMessage({ type: 'success', text: '个人信息更新成功' });
    } catch (err) {
      const errorMsg = axios.isAxiosError(err) ? err.response?.data?.msg : '更新个人信息失败';
      setMessage({ type: 'error', text: errorMsg || '更新个人信息失败' });
    } finally {
      setLoading(false);
    }
  };
  
  // 提交修改密码
  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setMessage(null);
    
    if (passwordForm.new_password !== passwordForm.confirm_password) {
      setMessage({ type: 'error', text: '两次输入的新密码不一致' });
      setLoading(false);
      return;
    }
    
    try {
      await changePassword({
        old_password: passwordForm.old_password,
        new_password: passwordForm.new_password,
      });
      setMessage({ type: 'success', text: '密码修改成功' });
      setPasswordForm({ old_password: '', new_password: '', confirm_password: '' });
    } catch (err) {
      const errorMsg = axios.isAxiosError(err) ? err.response?.data?.msg : '修改密码失败';
      setMessage({ type: 'error', text: errorMsg || '修改密码失败' });
    } finally {
      setLoading(false);
    }
  };
  
  // 发送邮箱验证码
  const handleSendCode = async () => {
    if (!emailForm.email) {
      setMessage({ type: 'error', text: '请输入邮箱地址' });
      return;
    }
    
    setLoading(true);
    setMessage(null);
    
    try {
      await sendVerifyCode({ email: emailForm.email });
      setMessage({ type: 'success', text: '验证码已发送到您的邮箱，15分钟内有效' });
    } catch (err) {
      const errorMsg = axios.isAxiosError(err) ? err.response?.data?.msg : '发送验证码失败';
      setMessage({ type: 'error', text: errorMsg || '发送验证码失败' });
    } finally {
      setLoading(false);
    }
  };
  
  // 提交邮箱验证
  const handleVerifyEmail = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setMessage(null);
    
    try {
      await verifyEmail(emailForm);
      setMessage({ type: 'success', text: '邮箱验证成功' });
      // 更新用户信息
      const res = await getUserInfo();
      setUser(res);
    } catch (err) {
      const errorMsg = axios.isAxiosError(err) ? err.response?.data?.msg : '邮箱验证失败';
      setMessage({ type: 'error', text: errorMsg || '邮箱验证失败' });
    } finally {
      setLoading(false);
    }
  };
  
  if (!user) {
    return <div className="flex items-center justify-center h-screen">加载中...</div>;
  }
  
  return (
    <div className="container mx-auto px-4 py-8 max-w-4xl">
      <h1 className="text-3xl font-bold mb-8">个人中心</h1>
      
      {/* 消息提示 */}
      {message && (
        <div className={`p-4 rounded mb-6 ${message.type === 'success' ? 'bg-green-50 text-green-700 border border-green-200' : 'bg-red-50 text-red-700 border border-red-200'}`}>
          {message.text}
        </div>
      )}
      
      {/* 标签页导航 */}
      <div className="flex border-b border-gray-200 mb-6">
        <button
          className={`px-4 py-2 font-medium ${activeTab === 'profile' ? 'text-blue-600 border-b-2 border-blue-600' : 'text-gray-600 hover:text-gray-900'}`}
          onClick={() => setActiveTab('profile')}
        >
          基本信息
        </button>
        <button
          className={`px-4 py-2 font-medium ${activeTab === 'security' ? 'text-blue-600 border-b-2 border-blue-600' : 'text-gray-600 hover:text-gray-900'}`}
          onClick={() => setActiveTab('security')}
        >
          安全设置
        </button>
        <button
          className={`px-4 py-2 font-medium ${activeTab === 'email' ? 'text-blue-600 border-b-2 border-blue-600' : 'text-gray-600 hover:text-gray-900'}`}
          onClick={() => setActiveTab('email')}
        >
          邮箱验证
        </button>
      </div>
      
      {/* 基本信息表单 */}
      {activeTab === 'profile' && (
        <form onSubmit={handleUpdateProfile} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">用户名</label>
            <input
              type="text"
              value={profileForm.username}
              onChange={(e) => setProfileForm({ ...profileForm, username: e.target.value })}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              required
            />
          </div>
          
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">头像 URL</label>
            <input
              type="url"
              value={profileForm.avatar}
              onChange={(e) => setProfileForm({ ...profileForm, avatar: e.target.value })}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
            {profileForm.avatar && (
              <img src={profileForm.avatar} alt="头像预览" className="w-20 h-20 rounded-full mt-2" />
            )}
          </div>
          
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">个人简介</label>
            <textarea
              value={profileForm.bio}
              onChange={(e) => setProfileForm({ ...profileForm, bio: e.target.value })}
              rows={4}
              maxLength={200}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="介绍一下自己吧..."
            />
            <p className="text-sm text-gray-500 mt-1">{profileForm.bio.length}/200</p>
          </div>
          
          <button
            type="submit"
            disabled={loading}
            className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {loading ? '保存中...' : '保存修改'}
          </button>
        </form>
      )}
      
      {/* 修改密码表单 */}
      {activeTab === 'security' && (
        <form onSubmit={handleChangePassword} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">旧密码</label>
            <input
              type="password"
              value={passwordForm.old_password}
              onChange={(e) => setPasswordForm({ ...passwordForm, old_password: e.target.value })}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              required
              minLength={6}
            />
          </div>
          
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">新密码</label>
            <input
              type="password"
              value={passwordForm.new_password}
              onChange={(e) => setPasswordForm({ ...passwordForm, new_password: e.target.value })}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              required
              minLength={6}
            />
          </div>
          
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">确认新密码</label>
            <input
              type="password"
              value={passwordForm.confirm_password}
              onChange={(e) => setPasswordForm({ ...passwordForm, confirm_password: e.target.value })}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              required
              minLength={6}
            />
          </div>
          
          <button
            type="submit"
            disabled={loading}
            className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {loading ? '修改中...' : '修改密码'}
          </button>
        </form>
      )}
      
      {/* 邮箱验证表单 */}
      {activeTab === 'email' && (
        <form onSubmit={handleVerifyEmail} className="space-y-4">
          <div className="mb-4 p-4 bg-yellow-50 border border-yellow-200 rounded-md">
            <p className="text-yellow-700">
              当前邮箱：<span className="font-semibold">{user.email}</span>
              {user.is_verified ? (
                <span className="ml-2 text-green-600">✓ 已验证</span>
              ) : (
                <span className="ml-2 text-red-600">✗ 未验证</span>
              )}
            </p>
          </div>
          
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">邮箱地址</label>
            <input
              type="email"
              value={emailForm.email}
              onChange={(e) => setEmailForm({ ...emailForm, email: e.target.value })}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              required
              placeholder="请输入您的邮箱地址"
            />
          </div>
          
          <div className="flex gap-2">
            <div className="flex-1">
              <label className="block text-sm font-medium text-gray-700 mb-1">验证码</label>
              <input
                type="text"
                value={emailForm.code}
                onChange={(e) => setEmailForm({ ...emailForm, code: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                required
                maxLength={6}
                placeholder="请输入6位验证码"
              />
            </div>
            <div className="flex items-end">
              <button
                type="button"
                onClick={handleSendCode}
                disabled={loading}
                className="px-4 py-2 bg-gray-100 text-gray-700 rounded-md hover:bg-gray-200 disabled:opacity-50 disabled:cursor-not-allowed h-[42px]"
              >
                {loading ? '发送中...' : '发送验证码'}
              </button>
            </div>
          </div>
          
          <button
            type="submit"
            disabled={loading}
            className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {loading ? '验证中...' : '验证邮箱'}
          </button>
        </form>
      )}
    </div>
  );
};

export default Profile;