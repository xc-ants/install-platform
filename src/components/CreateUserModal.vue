<template>
  <div v-if="show" class="modal-overlay" @click="closeModal">
    <div class="modal-content" @click.stop>
      <div class="modal-header">
        <h3>{{ editUser ? '编辑用户' : '创建新用户' }}</h3>
        <button class="modal-close" @click="closeModal">×</button>
      </div>
      
      <div class="modal-body">
        <form @submit.prevent="handleSubmit">
          <div class="form-group">
            <label for="username">用户名 *</label>
            <input
              id="username"
              v-model="form.username"
              type="text"
              class="form-control"
              placeholder="输入用户名"
              required
              :disabled="!!editUser"
              :class="{ 'error': errors.username, 'disabled': !!editUser }"
            />
            <span v-if="errors.username" class="error-message">{{ errors.username }}</span>
            <small v-if="editUser" class="form-help">用户名不可修改</small>
          </div>

          <div class="form-group">
            <label for="email">邮箱地址 *</label>
            <input
              id="email"
              v-model="form.email"
              type="email"
              class="form-control"
              placeholder="user@example.com"
              required
              :class="{ 'error': errors.email }"
            />
            <span v-if="errors.email" class="error-message">{{ errors.email }}</span>
          </div>

          <div class="form-group">
            <label for="password">{{ editUser ? '新密码' : '初始密码' }}</label>
            <input
              id="password"
              v-model="form.password"
              type="password"
              class="form-control"
              :placeholder="editUser ? '留空则不修改密码' : '留空则自动生成'"
            />
            <small class="form-help">{{ editUser ? '留空表示不修改密码' : '留空将自动生成8位随机密码' }}</small>
          </div>

          <div class="form-group">
            <label for="role">用户角色 *</label>
            <select id="role" v-model="form.role" class="form-control" required>
              <option v-for="role in roles" :key="role.value" :value="role.value">
                {{ role.label }} - {{ role.description }}
              </option>
            </select>
          </div>

          <div class="form-group">
            <label for="status">账户状态</label>
            <select id="status" v-model="form.status" class="form-control">
              <option value="active">启用</option>
              <option value="disabled">禁用</option>
            </select>
          </div>
        </form>
      </div>

      <div class="modal-footer">
        <button class="btn btn-secondary" @click="closeModal">
          取消
        </button>
        <button class="btn btn-primary" @click="handleSubmit" :disabled="submitting">
          <span class="btn-icon">{{ editUser ? '✏️' : '👥' }}</span>
          {{ submitting ? (editUser ? '保存中...' : '创建中...') : (editUser ? '保存修改' : '创建用户') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import { usersAPI } from '../utils/api'
import { apiWrapper, errorHandler, validator } from '../utils/errorHandler'

const props = defineProps({
  show: {
    type: Boolean,
    default: false
  },
  editUser: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'created', 'updated'])

const submitting = ref(false)
const roles = ref([
  { value: 'viewer', label: '观察者', description: '只读权限' },
  { value: 'operator', label: '操作员', description: '可执行构建、安装等操作' },
  { value: 'admin', label: '管理员', description: '拥有全部权限' }
])

const form = reactive({
  username: '',
  email: '',
  password: '',
  role: 'viewer',
  status: 'active'
})

const errors = reactive({
  username: '',
  email: ''
})

// 加载角色列表
const loadRoles = async () => {
  try {
    const result = await usersAPI.getRoles()
    if (result.data && result.data.success && result.data.roles) {
      roles.value = result.data.roles
    }
  } catch {
    roles.value = roles.value.length ? roles.value : [
      { value: 'admin', label: '管理员' },
      { value: 'operator', label: '操作员' },
      { value: 'viewer', label: '观察者' }
    ]
  }
}

const validateForm = () => {
  // 重置错误
  Object.keys(errors).forEach(key => {
    errors[key] = ''
  })

  let isValid = true

  // 验证用户名
  if (!validator.required(form.username, '用户名')) {
    errors.username = '用户名不能为空'
    isValid = false
  } else if (!validator.minLength(form.username, 3, '用户名')) {
    errors.username = '用户名至少3个字符'
    isValid = false
  } else if (!validator.maxLength(form.username, 20, '用户名')) {
    errors.username = '用户名不能超过20个字符'
    isValid = false
  } else if (!/^[a-zA-Z0-9_]+$/.test(form.username)) {
    errors.username = '用户名只能包含字母、数字和下划线'
    isValid = false
  }

  // 验证邮箱
  if (!validator.required(form.email, '邮箱地址')) {
    errors.email = '邮箱地址不能为空'
    isValid = false
  } else if (!validator.email(form.email)) {
    errors.email = '邮箱格式不正确'
    isValid = false
  }

  return isValid
}

const generatePassword = () => {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
  let password = ''
  for (let i = 0; i < 8; i++) {
    password += chars.charAt(Math.floor(Math.random() * chars.length))
  }
  return password
}

const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }

  submitting.value = true

  try {
    const userData = {
      username: form.username.trim(),
      email: form.email.trim(),
      role: form.role,
      status: form.status
    }

    // 如果没有提供密码，自动生成
    if (!form.password) {
      userData.password = generatePassword()
    } else {
      userData.password = form.password
    }

    // 判断是创建还是编辑
    if (props.editUser) {
      // 编辑模式 - 不更新用户名
      delete userData.username
      // 如果密码为空，不更新密码
      if (!form.password) {
        delete userData.password
      }
      
      const result = await apiWrapper.put(
        usersAPI.updateUser(props.editUser.id, userData),
        '用户更新成功'
      )

      if (result.success) {
        emit('updated', result.data)
        closeModal(true)
      }
    } else {
      // 创建模式
      const result = await apiWrapper.post(
        usersAPI.createUser(userData),
        '用户创建成功'
      )

      if (result.success) {
        emit('created', result.data)
        closeModal(true)
      }
    }
  } finally {
    submitting.value = false
  }
}

const closeModal = (force = false) => {
  if (force || !submitting.value) {
    emit('close')
    resetForm()
  }
}

const resetForm = () => {
  form.username = ''
  form.email = ''
  form.password = ''
  form.role = 'viewer'
  form.status = 'active'
  errors.username = ''
  errors.email = ''
}

// 监听show属性变化
watch(() => props.show, (newShow) => {
  if (newShow) {
    loadRoles()
    if (props.editUser) {
      // 编辑模式：填充用户数据
      form.username = props.editUser.username || ''
      form.email = props.editUser.email || ''
      form.password = ''  // 密码不回显
      form.role = props.editUser.role || 'viewer'
      form.status = props.editUser.status || 'active'
    } else {
      resetForm()
    }
  }
})

onMounted(() => {
  loadRoles()
})
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.7);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  backdrop-filter: blur(4px);
}

.modal-content {
  background: #252537;
  border: 1px solid #2d2d45;
  border-radius: 12px;
  width: 90%;
  max-width: 600px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24px;
  border-bottom: 1px solid #2d2d45;
}

.modal-header h3 {
  color: var(--text-primary);
  font-size: 20px;
  font-weight: 600;
  margin: 0;
}

.modal-close {
  background: none;
  border: none;
  color: var(--text-tertiary);
  font-size: 28px;
  cursor: pointer;
  padding: 0;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  transition: all 0.2s ease;
}

.modal-close:hover {
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.modal-body {
  padding: 24px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: var(--text-primary);
  font-size: 14px;
}

.form-control {
  width: 100%;
  padding: 12px 16px;
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  color: var(--text-secondary);
  font-size: 14px;
  transition: all 0.2s ease;
  box-sizing: border-box;
}

.form-control:focus {
  outline: none;
  border-color: var(--color-primary);
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.form-control.error {
  border-color: var(--color-danger);
}

.form-control.error:focus {
  border-color: var(--color-danger);
}

.form-control.disabled,
.form-control:disabled {
  background: var(--bg-secondary);
  color: var(--text-muted);
  cursor: not-allowed;
  opacity: 0.7;
}

.error-message {
  display: block;
  margin-top: 6px;
  font-size: 12px;
  color: var(--color-danger);
}

.form-help {
  display: block;
  margin-top: 6px;
  font-size: 12px;
  color: var(--text-tertiary);
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 24px;
  border-top: 1px solid var(--border-primary);
}

.btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 10px 18px;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s ease;
}

.btn-primary {
  background: var(--color-primary);
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background: var(--color-primary-dark);
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-secondary {
  background: var(--surface-primary);
  color: var(--text-secondary);
  border: 1px solid var(--border-primary);
}

.btn-secondary:hover {
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.btn-icon {
  font-size: 14px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .modal-content {
    width: 95%;
    margin: 20px;
  }
  
  .modal-header,
  .modal-body,
  .modal-footer {
    padding: 20px;
  }
  
  .modal-footer {
    flex-direction: column-reverse;
  }
  
  .btn {
    width: 100%;
    justify-content: center;
  }
}
</style>
