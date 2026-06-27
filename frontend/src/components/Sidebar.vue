<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useThemeStore } from '@/stores/theme'
import { useChatStore } from '@/stores/chat'

const router = useRouter()
const route = useRoute()
const theme = useThemeStore()
const chat = useChatStore()

const showThemePicker = ref(false)

const navItems = [
  { path: '/', icon: '💬', label: 'AI 对话' },
  { path: '/tools', icon: '🔧', label: '工具管理' },
  { path: '/issues', icon: '📋', label: '问题反馈' },
  { path: '/prometheus', icon: '📊', label: 'Prometheus' },
  { path: '/k8s', icon: '☸', label: 'K8s 集群' },
  { path: '/settings', icon: '⚙️', label: '系统设置' },
  { path: '/users', icon: '👥', label: '用户管理' },
]

function navigate(path: string) {
  router.push(path)
}

function isActive(path: string) {
  return route.path === path
}

function newChat() {
  chat.clearMessages()
  router.push('/')
}
</script>

<template>
  <aside class="sidebar">
    <div class="sidebar-header">
      <div class="logo">
        <span class="logo-icon">⚡</span>
        <span class="logo-text">WeAgent</span>
      </div>
    </div>

    <div class="nav-section">
      <button class="new-chat-btn" @click="newChat">
        <span>+</span> 新对话
      </button>

      <nav class="nav-list">
        <button
          v-for="item in navItems"
          :key="item.path"
          :class="['nav-item', { active: isActive(item.path) }]"
          @click="navigate(item.path)"
        >
          <span class="nav-icon">{{ item.icon }}</span>
          <span class="nav-label">{{ item.label }}</span>
        </button>
      </nav>
    </div>

    <div class="sidebar-footer">
      <div class="theme-section">
        <button class="theme-toggle" @click="showThemePicker = !showThemePicker">
          <span>🎨</span>
          <span>主题: {{ theme.currentTheme.label }}</span>
        </button>
        <div v-if="showThemePicker" class="theme-picker">
          <button
            v-for="t in theme.availableThemes"
            :key="t.name"
            :class="['theme-option', { active: theme.themeName === t.name }]"
            @click="theme.setTheme(t.name); showThemePicker = false"
          >
            <span class="theme-dot" :style="{ background: t.primary }"></span>
            <span>{{ t.label }}</span>
          </button>
        </div>
      </div>

      <div class="status-indicator">
        <span class="status-dot"></span>
        <span class="status-text">系统运行中</span>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  width: 240px;
  background: var(--color-surface);
  border-right: 1px solid rgba(255, 255, 255, 0.05);
  display: flex;
  flex-direction: column;
  padding: 0;
  flex-shrink: 0;
}

.sidebar-header {
  padding: 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.logo {
  display: flex;
  align-items: center;
  gap: 10px;
}

.logo-icon {
  font-size: 24px;
}

.logo-text {
  font-size: 20px;
  font-weight: 700;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.nav-section {
  flex: 1;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.new-chat-btn {
  width: 100%;
  padding: 10px 16px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
  transition: opacity 0.2s;
  display: flex;
  align-items: center;
  gap: 8px;
}

.new-chat-btn:hover {
  opacity: 0.9;
}

.nav-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: none;
  background: transparent;
  color: var(--color-text);
  opacity: 0.7;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
  text-align: left;
  width: 100%;
}

.nav-item:hover {
  opacity: 1;
  background: rgba(255, 255, 255, 0.05);
}

.nav-item.active {
  opacity: 1;
  background: rgba(255, 255, 255, 0.1);
  border-left: 2px solid var(--color-primary);
}

.nav-icon {
  font-size: 18px;
}

.sidebar-footer {
  padding: 16px;
  border-top: 1px solid rgba(255, 255, 255, 0.05);
}

.theme-section {
  position: relative;
  margin-bottom: 12px;
}

.theme-toggle {
  width: 100%;
  padding: 8px 12px;
  background: transparent;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  color: var(--color-text);
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  opacity: 0.7;
}

.theme-toggle:hover {
  opacity: 1;
}

.theme-picker {
  position: absolute;
  bottom: 100%;
  left: 0;
  right: 0;
  background: var(--color-surface);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  padding: 8px;
  margin-bottom: 4px;
  z-index: 100;
}

.theme-option {
  width: 100%;
  padding: 8px;
  background: transparent;
  border: none;
  border-radius: 6px;
  color: var(--color-text);
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.theme-option:hover {
  background: rgba(255, 255, 255, 0.1);
}

.theme-option.active {
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid var(--color-primary);
}

.theme-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}

.status-indicator {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  font-size: 12px;
  opacity: 0.5;
}

.status-dot {
  width: 8px;
  height: 8px;
  background: #00ff41;
  border-radius: 50%;
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}
</style>
