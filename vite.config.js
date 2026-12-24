import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

export default defineConfig(({ mode }) => {
  // 加载环境变量
  const env = loadEnv(mode, process.cwd(), '')
  
  // 开发模式下显示调试信息
  if (mode === 'development') {
    console.log(`Vite running in ${mode} mode`)
    console.log(`API Base URL: ${env.VITE_API_BASE_URL}`)
  }
  return {
    plugins: [vue()],
    
    // 开发服务器配置
    server: {
      port: 3000,
      host: '0.0.0.0',
      open: true,
      cors: true,
      proxy: {
        // 如果需要代理API请求到后端
        '/api': {
          target: env.VITE_API_BASE_URL || 'http://localhost:8080',
          changeOrigin: true,
          secure: false,
          ws: true
        }
      }
    },
    
    // 构建配置
    build: {
      outDir: 'dist',
      assetsDir: 'assets',
      sourcemap: mode === 'development',
      minify: mode === 'production',
      rollupOptions: {
        output: {
          manualChunks: {
            vue: ['vue', 'vue-router'],
            utils: ['./src/utils/http.js', './src/config/index.js']
          }
        }
      },
      chunkSizeWarningLimit: 1000
    },
    
    // 路径解析
    resolve: {
      alias: {
        '@': resolve(__dirname, 'src')
      }
    },
    
    // 环境变量
    define: {
      __APP_VERSION__: JSON.stringify(env.VITE_APP_VERSION || '2.1.0'),
      __APP_ENV__: JSON.stringify(mode),
      __API_BASE_URL__: JSON.stringify(env.VITE_API_BASE_URL)
    },
    
    // 优化配置
    optimizeDeps: {
      include: ['vue', 'vue-router']
    }
  }
})
