// 环境配置管理
export const config = {
  // 应用基本信息
  app: {
    title: import.meta.env.VITE_APP_TITLE || 'RM构建系统',
    version: import.meta.env.VITE_APP_VERSION || '2.1.0',
    defaultRegistry: import.meta.env.VITE_DEFAULT_REGISTRY || 'registry.rongma.tech/public'
  },

  // API配置
  api: {
    // 使用相对路径，自动继承当前页面的协议和域名
    baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
    timeout: parseInt(import.meta.env.VITE_API_TIMEOUT) || 10000,
    enableMock: import.meta.env.VITE_ENABLE_MOCK === 'true'
  },

  // 功能开关
  features: {
    enableDebug: import.meta.env.VITE_ENABLE_DEBUG === 'true',
    enableNotifications: import.meta.env.VITE_ENABLE_NOTIFICATIONS !== 'false',
    enableSyntaxHighlight: import.meta.env.VITE_ENABLE_SYNTAX_HIGHLIGHT !== 'false'
  },

  // 开发工具
  dev: {
    logLevel: import.meta.env.DEV ? 'debug' : 'error',
    showPerformanceMetrics: import.meta.env.VITE_ENABLE_DEBUG === 'true'
  }
}

// 环境检测
export const environment = {
  isDevelopment: import.meta.env.DEV,
  isProduction: import.meta.env.PROD,
  isTest: import.meta.env.MODE === 'test',
  mode: import.meta.env.MODE
}

// 调试日志
export const logger = {
  debug: (...args) => {
    if (config.features.enableDebug) {
      console.log('[DEBUG]', ...args)
    }
  },
  info: (...args) => {
    if (config.features.enableDebug) {
      console.info('[INFO]', ...args)
    }
  },
  warn: (...args) => {
    console.warn('[WARN]', ...args)
  },
  error: (...args) => {
    console.error('[ERROR]', ...args)
  }
}

// API请求配置
export const apiConfig = {
  baseURL: config.api.baseURL,
  timeout: config.api.timeout,
  headers: {
    'Content-Type': 'application/json'
  },
  // 请求拦截器配置
  interceptors: {
    request: {
      onFulfilled: (config) => {
        logger.debug('API Request:', config.method?.toUpperCase(), config.url)
        return config
      },
      onRejected: (error) => {
        logger.error('API Request Error:', error)
        return Promise.reject(error)
      }
    },
    response: {
      onFulfilled: (response) => {
        logger.debug('API Response:', response.status)
        return response
      },
      onRejected: (error) => {
        logger.error('API Response Error:', error)
        return Promise.reject(error)
      }
    }
  }
}

// Mock数据配置
export const mockConfig = {
  enabled: config.api.enableMock,
  delay: 500, // 模拟网络延迟
  errorRate: 0.1 // 10%的错误率用于测试
}

// 导出默认配置
export default config