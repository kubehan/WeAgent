<script setup lang="ts">
import { ref, onMounted } from 'vue'

interface ConfigItem {
  id: number
  key: string
  value: string
  category: string
  label: string
  updated_at: string
}

const categories = ref<Record<string, ConfigItem[]>>({})
const loading = ref(true)
const saving = ref(false)
const activeCategory = ref('llm')
const successMsg = ref('')

async function fetchConfig() {
  try {
    const res = await fetch('/api/config')
    categories.value = await res.json()
  } catch (e) {
    console.error('fetch config failed', e)
  } finally {
    loading.value = false
  }
}

async function saveConfig(key: string, value: string) {
  saving.value = true
  try {
    await fetch(`/api/config/${key}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ value }),
    })
    successMsg.value = '保存成功'
    setTimeout(() => { successMsg.value = '' }, 2000)
  } catch (e) {
    console.error('save config failed', e)
  } finally {
    saving.value = false
  }
}

const catLabels: Record<string, string> = {
  llm: '大模型配置',
  wework: '企业微信',
  agent: 'Agent 设置',
  server: '服务设置',
  app: '应用信息',
  notification: '通知设置',
}

onMounted(fetchConfig)
</script>

<template>
  <div class="settings-view">
    <div class="page-header">
      <h1>系统设置</h1>
      <p>管理系统所有配置项，修改后即时生效</p>
    </div>

    <div v-if="successMsg" class="toast">{{ successMsg }}</div>

    <div class="settings-layout">
      <div class="settings-nav">
        <button
          v-for="(items, cat) in categories"
          :key="cat"
          :class="['nav-item', { active: activeCategory === cat }]"
          @click="activeCategory = cat"
        >
          {{ catLabels[cat] || cat }}
        </button>
      </div>

      <div class="settings-content">
        <div v-if="loading" class="loading">加载中...</div>

        <div v-else-if="categories[activeCategory]" class="config-list">
          <div
            v-for="item in categories[activeCategory]"
            :key="item.id"
            class="config-item"
          >
            <div class="config-label">
              <span class="label-text">{{ item.label }}</span>
              <span class="label-key">{{ item.key }}</span>
            </div>
            <div class="config-input">
              <input
                v-if="!item.key.includes('secret') && !item.key.includes('api_key') && !item.key.includes('password')"
                :value="item.value"
                class="input"
                @change="saveConfig(item.key, ($event.target as HTMLInputElement).value)"
              />
              <input
                v-else
                :value="item.value"
                type="password"
                class="input"
                @change="saveConfig(item.key, ($event.target as HTMLInputElement).value)"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-view {
  padding: 32px;
  height: 100%;
  overflow-y: auto;
}

.page-header { margin-bottom: 32px; }
.page-header h1 { font-size: 24px; font-weight: 700; margin: 0; }
.page-header p { opacity: 0.5; margin-top: 8px; font-size: 14px; }

.toast {
  position: fixed;
  top: 20px;
  right: 20px;
  padding: 12px 24px;
  background: #00ff41;
  color: #000;
  border-radius: 8px;
  font-weight: 600;
  z-index: 1000;
  animation: fadeIn 0.3s;
}

.settings-layout {
  display: flex;
  gap: 24px;
}

.settings-nav {
  width: 200px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.nav-item {
  padding: 10px 14px;
  background: transparent;
  border: none;
  border-radius: 8px;
  color: var(--color-text);
  opacity: 0.6;
  cursor: pointer;
  text-align: left;
  font-size: 14px;
  transition: all 0.2s;
}

.nav-item:hover { opacity: 1; background: rgba(255,255,255,0.05); }
.nav-item.active { opacity: 1; background: var(--color-surface); border-left: 2px solid var(--color-primary); }

.settings-content {
  flex: 1;
  background: var(--color-surface);
  border: 1px solid rgba(255,255,255,0.05);
  border-radius: 12px;
  padding: 24px;
}

.config-list { display: flex; flex-direction: column; gap: 16px; }

.config-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.config-label {
  min-width: 200px;
}

.label-text {
  display: block;
  font-size: 14px;
  font-weight: 600;
}

.label-key {
  display: block;
  font-size: 11px;
  opacity: 0.4;
  margin-top: 2px;
  font-family: monospace;
}

.config-input {
  flex: 1;
  max-width: 400px;
}

.input {
  width: 100%;
  padding: 10px 14px;
  background: rgba(0,0,0,0.3);
  border: 1px solid rgba(255,255,255,0.1);
  border-radius: 8px;
  color: var(--color-text);
  font-size: 14px;
  outline: none;
  box-sizing: border-box;
}

.input:focus { border-color: var(--color-primary); }
.loading { opacity: 0.5; padding: 40px; text-align: center; }

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(-10px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
