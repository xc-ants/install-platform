// HTTP请求工具 - 支持多环境配置
import { apiConfig, mockConfig, logger } from '../config'

// 创建HTTP客户端
class HttpClient {
  constructor() {
    this.baseURL = apiConfig.baseURL
    this.timeout = apiConfig.timeout
    this.interceptors = apiConfig.interceptors
  }

  // 请求拦截器
  async request(config) {
    try {
      // 应用请求拦截器
      if (this.interceptors.request.onFulfilled) {
        config = await this.interceptors.request.onFulfilled(config)
      }

      // 构建完整URL
      const url = this.buildURL(config.url)
      
      // 设置默认配置（注意：先展开 config，再设置 url，避免被覆盖）
      const requestConfig = {
        ...config,
        url,
        method: config.method || 'GET',
        credentials: 'include',  // 携带 cookie，保持登录状态
        headers: {
          ...apiConfig.headers,
          ...config.headers
        }
      }

      // 处理请求体
      if (config.data && ['POST', 'PUT', 'PATCH', 'DELETE'].includes(requestConfig.method)) {
        requestConfig.body = JSON.stringify(config.data)
        delete requestConfig.data
      }

      // 设置超时
      const controller = new AbortController()
      const timeoutId = setTimeout(() => controller.abort(), this.timeout)
      requestConfig.signal = controller.signal

      logger.debug('HTTP Request:', requestConfig.method, requestConfig.url)
      // 发送请求
      const response = await fetch(requestConfig.url, requestConfig)
      clearTimeout(timeoutId)

      // 应用响应拦截器
      let processedResponse = response
      if (this.interceptors.response.onFulfilled) {
        processedResponse = await this.interceptors.response.onFulfilled(response)
      }

      // 解析响应
      const data = await this.parseResponse(processedResponse)

      logger.debug('HTTP Response:', response.status, data)


      // 处理 401 未授权错误，跳转到登录页
      if (response.status === 401) {
        // Redirecting to login page due to 401
        // 避免在登录页时重复跳转
        if (!window.location.pathname.includes('/login')) {
          window.location.href = '/login'
        }
        return data
      }

      return data

    } catch (error) {
      // 应用错误拦截器
      if (this.interceptors.request.onRejected) {
        await this.interceptors.request.onRejected(error)
      }
      if (this.interceptors.response.onRejected) {
        await this.interceptors.response.onRejected(error)
      }

      logger.error('HTTP Error:', error)
      throw this.handleError(error)
    }
  }

  // 构建完整URL
  buildURL(url) {

    if (!url || typeof url !== 'string') {

      return this.baseURL
    }
    
    // 如果是完整URL，直接返回
    if (url.startsWith('http://') || url.startsWith('https://')) {
      return url
    }
    
    // 拼接baseURL和相对路径
    const baseURL = this.baseURL.endsWith('/') ? this.baseURL.slice(0, -1) : this.baseURL
    const path = url.startsWith('/') ? url : `/${url}`
    const fullURL = baseURL + path

    return fullURL
  }

  // 解析响应
  async parseResponse(response) {
    const contentType = response.headers.get('content-type')

    
    if (contentType?.includes('application/json')) {
      const data = await response.json()

      
      // 统一响应格式
      if (data.code !== undefined) {
        return {
          success: data.code === 0,
          data: data.data,
          message: data.message,
          code: data.code
        }
      }
      
      return {
        success: response.ok,
        data: data,
        message: data.message || (response.ok ? 'Success' : 'Request failed'),
        status: response.status
      }
    }
    
    // 非JSON响应
    const textData = await response.text()

    return {
      success: response.ok,
      data: textData,
      message: response.ok ? 'Success' : 'Request failed',
      status: response.status
    }
  }

  // 错误处理
  handleError(error) {
    if (error.name === 'AbortError') {
      return new Error('请求超时')
    }
    
    if (error.response) {
      // HTTP错误
      const status = error.response.status
      const message = this.getErrorMessage(status, error.response.data?.message)
      return new Error(message)
    }
    
    if (error.request) {
      // 网络错误
      return new Error('网络连接失败，请检查网络设置')
    }
    
    // 其他错误
    return error
  }

  // 获取错误消息
  getErrorMessage(status, defaultMessage) {
    const statusMessages = {
      400: '请求参数错误',
      401: '未授权，请重新登录',
      403: '权限不足',
      404: '请求的资源不存在',
      405: '请求方法不被允许',
      408: '请求超时',
      429: '请求过于频繁',
      500: '服务器内部错误',
      502: '网关错误',
      503: '服务不可用',
      504: '网关超时'
    }
    
    return defaultMessage || statusMessages[status] || `请求失败 (${status})`
  }

  // HTTP方法
  get(url, config = {}) {

    return this.request({ ...config, method: 'GET', url })
  }

  post(url, data, config = {}) {
    return this.request({ ...config, method: 'POST', url, data })
  }

  put(url, data, config = {}) {
    return this.request({ ...config, method: 'PUT', url, data })
  }

  patch(url, data, config = {}) {
    return this.request({ ...config, method: 'PATCH', url, data })
  }

  delete(url, config = {}) {
    return this.request({ ...config, method: 'DELETE', url })
  }
}

// 创建HTTP客户端实例
export const http = new HttpClient()

// Mock数据客户端（用于开发）
export class MockHttpClient {
  constructor() {
    this.enabled = mockConfig.enabled
    this.delay = mockConfig.delay
    this.errorRate = mockConfig.errorRate
  }

  async request(config) {
    if (!this.enabled) {
      // 如果未启用Mock，使用真实HTTP客户端
      return http.request(config)
    }

    // 模拟网络延迟
    await this.delayRandom()

    // 模拟随机错误
    if (Math.random() < this.errorRate) {
      throw new Error('模拟网络错误')
    }

    // 返回Mock数据
    return this.getMockData(config)
  }

  delayRandom() {
    const delay = this.delay + Math.random() * 500
    return new Promise(resolve => setTimeout(resolve, delay))
  }

  getMockData(config) {
    const mockData = {
      // 项目Mock数据
      '/api/projects': {
        success: true,
        data: {
          projects: [
            {
              id: 1,
              name: '示例项目1',
              description: '这是一个示例项目',
              repo: 'https://github.com/example/project1.git',
              tag: 'main',
              status: 'active',
              created_at: '2024-01-15T10:30:00Z'
            },
            {
              id: 2,
              name: '示例项目2',
              description: '另一个示例项目',
              repo: 'https://github.com/example/project2.git',
              tag: 'develop',
              status: 'active',
              created_at: '2024-01-10T14:20:00Z'
            }
          ]
        }
      },
      
      // 用户Mock数据
      '/api/users': {
        success: true,
        data: {
          users: [
            {
              id: 1,
              username: 'admin',
              email: 'admin@example.com',
              role: 'admin',
              status: 'active',
              quota: 100,
              created_at: '2024-01-01T00:00:00Z'
            }
          ]
        }
      },
      
      // 系统Mock数据
      '/api/system/stats': {
        success: true,
        data: {
          userCount: 5,
          activeUserCount: 3,
          projectCount: 8,
          buildCount: 25,
          cpuUsage: 35,
          memoryUsage: 60,
          diskUsage: 45
        }
      }
    }

    // 根据URL返回对应的Mock数据
    const url = config.url || ''
    const mockResponse = mockData[url] || {
      success: true,
      data: null,
      message: 'Mock data not available for this endpoint'
    }

    return mockResponse
  }

  get(url, config = {}) {
    return this.request({ ...config, method: 'GET', url })
  }

  post(url, data, config = {}) {
    return this.request({ ...config, method: 'POST', url, data })
  }

  put(url, data, config = {}) {
    return this.request({ ...config, method: 'PUT', url, data })
  }

  delete(url, config = {}) {
    return this.request({ ...config, method: 'DELETE', url })
  }
}

// 根据配置选择HTTP客户端
export const httpClient = mockConfig.enabled ? new MockHttpClient() : http

// 导出默认HTTP客户端（向后兼容）
export default http
