<template>
  <div class="login-page">
    <div class="login-container">
      <div class="login-header">
        <h1>🚀 打包安装平台</h1>
        <p>请登录以继续</p>
      </div>

      <div v-if="errorMessage" class="error-message">
        {{ errorMessage }}
      </div>

      <form @submit.prevent="handleLogin">
        <div class="form-group">
          <label for="username">用户名</label>
          <input 
            type="text" 
            id="username" 
            v-model="form.username" 
            required 
            autocomplete="username"
            placeholder="请输入用户名"
          />
        </div>

        <div class="form-group">
          <label for="password">密码</label>
          <input 
            type="password" 
            id="password" 
            v-model="form.password" 
            required 
            autocomplete="current-password"
            placeholder="请输入密码"
          />
        </div>

        <div class="remember-me">
          <input type="checkbox" id="rememberMe" v-model="form.rememberMe" />
          <label for="rememberMe">记住我</label>
        </div>

        <button type="submit" class="login-btn" :disabled="isLoading">
          {{ isLoading ? '登录中...' : '登录' }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { authAPI } from '../utils/api'

const router = useRouter()

const isLoading = ref(false)
const errorMessage = ref('')

const form = reactive({
  username: '',
  password: '',
  rememberMe: false
})

const handleLogin = async () => {
  // 验证表单
  if (!form.username || !form.password) {
    errorMessage.value = '请输入用户名和密码'
    return
  }

  isLoading.value = true
  errorMessage.value = ''

  try {
    const response = await authAPI.login({
      username: form.username,
      password: form.password,
      rememberMe: form.rememberMe
    })

    // 检查登录是否成功
    if (response.success) {
      // 登录成功，跳转到首页
      router.push('/')
    } else {
      errorMessage.value = response.message || '登录失败'
    }
  } catch {
    errorMessage.value = '登录请求失败，请检查网络连接'
  } finally {
    isLoading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1e1e2e 0%, #2d2d45 100%);
}

.login-container {
  background: #252537;
  padding: 40px;
  border-radius: 12px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.4);
  width: 100%;
  max-width: 400px;
  border: 1px solid #2d2d45;
}

.login-header {
  text-align: center;
  margin-bottom: 30px;
}

.login-header h1 {
  font-size: 26px;
  color: #ffffff;
  margin-bottom: 10px;
}

.login-header p {
  color: #808092;
  font-size: 14px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  color: #b0b0c0;
  font-weight: 500;
  font-size: 14px;
}

.form-group input {
  width: 100%;
  padding: 12px 16px;
  background: #1e1e2e;
  border: 1px solid #2d2d45;
  border-radius: 8px;
  color: #ffffff;
  font-size: 14px;
  transition: all 0.2s;
  box-sizing: border-box;
}

.form-group input:focus {
  outline: none;
  border-color: #0066ff;
  background: #2a2a3e;
}

.form-group input::placeholder {
  color: #6b7280;
}

.remember-me {
  display: flex;
  align-items: center;
  margin-bottom: 24px;
}

.remember-me input {
  margin-right: 8px;
  width: 16px;
  height: 16px;
  accent-color: #0066ff;
}

.remember-me label {
  color: #808092;
  font-size: 14px;
  cursor: pointer;
}

.login-btn {
  width: 100%;
  padding: 14px;
  background: linear-gradient(135deg, #0066ff 0%, #0052cc 100%);
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.login-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 102, 255, 0.4);
}

.login-btn:active:not(:disabled) {
  transform: translateY(0);
}

.login-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.error-message {
  background: rgba(239, 68, 68, 0.15);
  color: #f87171;
  padding: 12px;
  border-radius: 8px;
  margin-bottom: 20px;
  font-size: 14px;
  border: 1px solid rgba(239, 68, 68, 0.3);
}

/* 响应式 */
@media (max-width: 480px) {
  .login-container {
    margin: 20px;
    padding: 30px 24px;
  }
  
  .login-header h1 {
    font-size: 22px;
  }
}
</style>
