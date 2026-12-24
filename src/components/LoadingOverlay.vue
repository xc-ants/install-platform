<template>
  <div v-if="loading" class="loading-overlay" :class="{ 'fullscreen': fullscreen, 'contained': !fullscreen }">
    <div class="loading-content">
      <div class="loading-spinner"></div>
      <p v-if="message" class="loading-message">{{ message }}</p>
    </div>
  </div>
</template>

<script>
import { ref } from 'vue'

export const useLoading = () => {
  const loading = ref(false)
  const message = ref('')
  
  const setLoading = (isLoading, msg = '') => {
    loading.value = isLoading
    message.value = msg
  }
  
  const withLoading = async (callback, msg = '加载中...') => {
    try {
      setLoading(true, msg)
      const result = await callback()
      return result
    } finally {
      setLoading(false)
    }
  }
  
  return {
    loading,
    message,
    setLoading,
    withLoading
  }
}

export default {
  name: 'LoadingOverlay',
  props: {
    loading: {
      type: Boolean,
      default: false
    },
    message: {
      type: String,
      default: ''
    },
    fullscreen: {
      type: Boolean,
      default: true
    }
  }
}
</script>

<style scoped>
.loading-overlay {
  display: flex;
  align-items: center;
  justify-content: center;
  backdrop-filter: blur(4px);
}

.loading-overlay.fullscreen {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(30, 30, 46, 0.8);
  z-index: 9998;
}

.loading-overlay.contained {
  position: absolute;
  inset: 0;
  background: color-mix(in srgb, var(--surface-primary) 78%, transparent);
  z-index: 2;
  border-radius: inherit;
}

.loading-content {
  text-align: center;
  color: var(--text-primary, white);
}

.loading-spinner {
  width: 50px;
  height: 50px;
  border: 3px solid color-mix(in srgb, var(--text-primary, white) 20%, transparent);
  border-top: 3px solid var(--color-primary, #3b82f6);
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 20px;
}

.loading-message {
  font-size: 16px;
  margin: 0;
  opacity: 0.9;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}
</style>
