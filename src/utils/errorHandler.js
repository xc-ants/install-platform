import { useNotification } from '../components/NotificationSystem.vue'

// 全局错误处理器
export const errorHandler = {
  // 处理API错误
  handleApiError: (error, defaultMessage = '操作失败') => {
    const { addNotification } = useNotification()
    
    let message = defaultMessage
    
    if (error.response) {
      // 服务器响应错误
      const status = error.response.status
      const data = error.response.data
      
      switch (status) {
        case 400:
          message = data.message || '请求参数错误'
          break
        case 401:
          message = '登录已过期，请重新登录'
          break
        case 403:
          message = '没有操作权限'
          break
        case 404:
          message = '请求的资源不存在'
          break
        case 500:
          message = '服务器内部错误'
          break
        case 502:
          message = '服务器连接失败'
          break
        case 503:
          message = '服务暂时不可用'
          break
        default:
          message = data.message || `请求失败 (${status})`
      }
    } else if (error.request) {
      // 网络错误
      message = '网络连接失败，请检查网络设置'
    } else {
      // 其他错误
      message = error.message || defaultMessage
    }
    
    addNotification(message, 'error', 5000)

    return message
  },
  
  // 处理成功消息
  handleSuccess: (message = '操作成功') => {
    const { addNotification } = useNotification()
    addNotification(message, 'success', 3000)
  },
  
  // 处理警告消息
  handleWarning: (message) => {
    const { addNotification } = useNotification()
    addNotification(message, 'warning', 4000)
  },
  
  // 处理信息消息
  handleInfo: (message) => {
    const { addNotification } = useNotification()
    addNotification(message, 'info', 4000)
  }
}

// API请求包装器
export const apiWrapper = {
  // 包装GET请求
  get: async (apiCall) => {
    try {
      const response = await apiCall
      // response 是 http.js parseResponse 返回的格式: { success, data, message }
      // data 中包含后端返回的实际数据
      if (response.success) {
        return { success: true, data: response.data || response }
      } else {
        const errMsg = response.message || response.data?.message || '获取数据失败'
        errorHandler.handleApiError({ message: errMsg }, errMsg)
        return { success: false, message: errMsg }
      }
    } catch (error) {
      errorHandler.handleApiError(error)
      return { success: false, error }
    }
  },
  
  // 包装POST请求
  post: async (apiCall, successMessage = '创建成功') => {
    try {
      const response = await apiCall
      // response.data 是后端返回的 JSON: { success: true, message: "xxx", user: {...} }
      const backendData = response.data || response
      const isSuccess = response.success === true || backendData.success === true || backendData.code === 0
      
      if (isSuccess) {
        errorHandler.handleSuccess(successMessage)
        return { success: true, data: backendData }
      } else {
        // API 返回失败
        const errMsg = backendData.message || backendData.msg || response.message || '操作失败'
        errorHandler.handleApiError({ message: errMsg }, errMsg)
        return { success: false, data: backendData, message: errMsg }
      }
    } catch (error) {
      errorHandler.handleApiError(error)
      return { success: false, error }
    }
  },
  
  // 包装PUT请求
  put: async (apiCall, successMessage = '更新成功') => {
    try {
      const response = await apiCall
      const backendData = response.data || response
      const isSuccess = response.success === true || backendData.success === true || backendData.code === 0
      
      if (isSuccess) {
        errorHandler.handleSuccess(successMessage)
        return { success: true, data: backendData }
      } else {
        const errMsg = backendData.message || backendData.msg || response.message || '操作失败'
        errorHandler.handleApiError({ message: errMsg }, errMsg)
        return { success: false, data: backendData, message: errMsg }
      }
    } catch (error) {
      errorHandler.handleApiError(error)
      return { success: false, error }
    }
  },
  
  // 包装DELETE请求
  delete: async (apiCall, successMessage = '删除成功') => {
    try {
      const response = await apiCall
      const backendData = response.data || response
      const isSuccess = response.success === true || backendData.success === true || backendData.code === 0
      
      if (isSuccess) {
        errorHandler.handleSuccess(successMessage)
        return { success: true, data: backendData }
      } else {
        const errMsg = backendData.message || backendData.msg || response.message || '操作失败'
        errorHandler.handleApiError({ message: errMsg }, errMsg)
        return { success: false, data: backendData, message: errMsg }
      }
    } catch (error) {
      errorHandler.handleApiError(error)
      return { success: false, error }
    }
  }
}

// 表单验证器
export const validator = {
  required: (value, fieldName) => {
    if (!value || value.toString().trim() === '') {
      errorHandler.handleWarning(`${fieldName}不能为空`)
      return false
    }
    return true
  },
  
  minLength: (value, minLength, fieldName) => {
    if (value && value.length < minLength) {
      errorHandler.handleWarning(`${fieldName}至少需要${minLength}个字符`)
      return false
    }
    return true
  },
  
  maxLength: (value, maxLength, fieldName) => {
    if (value && value.length > maxLength) {
      errorHandler.handleWarning(`${fieldName}不能超过${maxLength}个字符`)
      return false
    }
    return true
  },
  
  email: (value) => {
    const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
    if (value && !emailPattern.test(value)) {
      errorHandler.handleWarning('邮箱格式不正确')
      return false
    }
    return true
  },
  
  url: (value) => {
    try {
      if (value) new URL(value)
      return true
    } catch {
      errorHandler.handleWarning('URL格式不正确')
      return false
    }
  }
}