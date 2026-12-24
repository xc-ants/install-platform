<template>
  <div v-if="state.visible" class="confirm-overlay" @click.self="cancel">
    <div class="confirm-dialog">
      <div class="confirm-header">
        <div>
          <span class="confirm-kicker">Confirm</span>
          <h3>{{ state.title }}</h3>
        </div>
        <button class="confirm-close" @click="cancel">&times;</button>
      </div>
      <div class="confirm-body">
        <p>{{ state.message }}</p>
      </div>
      <div class="confirm-footer">
        <button class="btn btn-secondary" @click="cancel">{{ state.cancelText }}</button>
        <button class="btn" :class="state.confirmClass" @click="confirm">{{ state.confirmText }}</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { confirmState, resolveConfirm } from '../composables/useConfirm'

const state = confirmState

const close = (result) => {
  resolveConfirm(result)
}

const confirm = () => close(true)
const cancel = () => close(false)
</script>

<style scoped>
.confirm-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.45);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 2000;
  backdrop-filter: blur(4px);
}

.confirm-dialog {
  width: min(92vw, 460px);
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 16px;
  box-shadow: 0 24px 60px rgba(0, 0, 0, 0.2);
  overflow: hidden;
}

.confirm-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 18px 20px 12px;
  border-bottom: 1px solid var(--border-primary);
}

.confirm-kicker {
  display: inline-block;
  margin-bottom: 6px;
  color: var(--text-tertiary);
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

.confirm-header h3 {
  margin: 0;
  color: var(--text-primary);
  font-size: 20px;
}

.confirm-close {
  width: 34px;
  height: 34px;
  border: none;
  border-radius: 10px;
  background: var(--surface-secondary);
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 20px;
}

.confirm-body {
  padding: 18px 20px;
  color: var(--text-secondary);
  line-height: 1.7;
}

.confirm-body p {
  margin: 0;
}

.confirm-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 0 20px 20px;
}

.btn {
  min-width: 88px;
  height: 40px;
  padding: 0 14px;
  border-radius: 10px;
  border: 1px solid transparent;
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
}

.btn-secondary {
  background: var(--surface-secondary);
  color: var(--text-primary);
  border-color: var(--border-primary);
}

.btn-primary {
  background: var(--color-primary);
  color: white;
}

.btn-danger {
  background: var(--color-danger);
  color: white;
}
</style>
