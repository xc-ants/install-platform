<template>
  <header class="system-header">
    <div class="header-left">
      <div class="brand-logo">
        <div class="shield-icon">Rm</div>
        <div class="brand-text">构建平台</div>
      </div>
    </div>
    <!-- <div class="header-right">
      <div class="current-page">首页</div>
    </div> -->
  </header>
</template>

<script setup>
// 顶部系统标识组件逻辑
</script>

<style scoped>
.system-header {
  height: 60px;
  background: var(--bg-primary);
  border-bottom: 1px solid var(--border-primary);
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 25px;
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 1000;
  transition: background-color 0.3s, border-color 0.3s;
}

.header-left {
  display: flex;
  align-items: center;
}

.brand-logo {
  display: flex;
  align-items: center;
  gap: 12px;
}

.shield-icon {
  width: 40px;
  height: 40px;
  background: var(--color-danger);
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  color: white;
  font-weight: bold;
  transition: background-color 0.3s;
}

.brand-text {
  font-size: 22px;
  font-weight: 700;
  color: var(--text-primary);
  letter-spacing: 1px;
  transition: color 0.3s;
}
</style>