<script setup lang="ts">
import { ref, onMounted } from 'vue'
import type { ToolDefinition } from '@/types'
import { api } from '@/api/client'

const tools = ref<ToolDefinition[]>([])
const loading = ref(true)
const selectedTool = ref<ToolDefinition | null>(null)
const showDetail = ref(false)

onMounted(async () => {
  try {
    tools.value = await api.getTools()
  } catch (e) {
    console.error('Failed to fetch tools:', e)
  } finally {
    loading.value = false
  }
})

function viewDetail(tool: ToolDefinition) {
  selectedTool.value = tool
  showDetail.value = true
}

function closeDetail() {
  showDetail.value = false
  selectedTool.value = null
}
</script>

<template>
  <div class="tools-view">
    <div class="page-header">
      <h1>工具管理</h1>
      <p>管理系统可用的工具，支持自定义扩展</p>
    </div>

    <div v-if="loading" class="loading">
      <span class="loader"></span>
    </div>

    <div v-else class="tools-grid">
      <div v-for="tool in tools" :key="tool.name" class="tool-card" @click="viewDetail(tool)">
        <div class="tool-header">
          <span class="tool-icon">🔧</span>
          <h3>{{ tool.name }}</h3>
        </div>
        <p class="tool-desc">{{ tool.description }}</p>
        <div class="tool-status">
          <span class="status-badge active">已启用</span>
        </div>
      </div>

      <div class="tool-card add-tool">
        <div class="add-icon">+</div>
        <h3>自定义工具</h3>
        <p class="tool-desc">注入自定义 API 或业务逻辑</p>
      </div>
    </div>

    <div v-if="showDetail && selectedTool" class="modal-overlay" @click="closeDetail">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h2>{{ selectedTool.name }}</h2>
          <button class="close-btn" @click="closeDetail">✕</button>
        </div>
        <div class="modal-body">
          <div class="detail-section">
            <h4>描述</h4>
            <p>{{ selectedTool.description }}</p>
          </div>
          <div class="detail-section">
            <h4>参数</h4>
            <pre class="code-block">{{ JSON.stringify(selectedTool.parameters, null, 2) }}</pre>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tools-view {
  padding: 32px;
  overflow-y: auto;
  height: 100%;
}

.page-header {
  margin-bottom: 32px;
}

.page-header h1 {
  font-size: 24px;
  font-weight: 700;
  margin: 0;
}

.page-header p {
  opacity: 0.5;
  margin-top: 8px;
  font-size: 14px;
}

.tools-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.tool-card {
  background: var(--color-surface);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 12px;
  padding: 20px;
  cursor: pointer;
  transition: all 0.2s;
}

.tool-card:hover {
  border-color: var(--color-primary);
  transform: translateY(-2px);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.tool-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
}

.tool-icon {
  font-size: 20px;
}

.tool-header h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}

.tool-desc {
  font-size: 13px;
  opacity: 0.6;
  line-height: 1.5;
  margin: 0 0 16px 0;
}

.tool-status {
  display: flex;
  gap: 8px;
}

.status-badge {
  padding: 4px 10px;
  border-radius: 20px;
  font-size: 11px;
  font-weight: 600;
}

.status-badge.active {
  background: rgba(0, 255, 65, 0.1);
  color: #00ff41;
}

.add-tool {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  border: 2px dashed rgba(255, 255, 255, 0.1);
  min-height: 150px;
}

.add-icon {
  font-size: 32px;
  opacity: 0.3;
  margin-bottom: 8px;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: var(--color-surface);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 16px;
  padding: 24px;
  max-width: 600px;
  width: 90%;
  max-height: 80vh;
  overflow-y: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.modal-header h2 {
  margin: 0;
  font-size: 20px;
}

.close-btn {
  background: transparent;
  border: none;
  color: var(--color-text);
  font-size: 18px;
  cursor: pointer;
  opacity: 0.5;
}

.close-btn:hover { opacity: 1; }

.detail-section {
  margin-bottom: 16px;
}

.detail-section h4 {
  margin: 0 0 8px 0;
  font-size: 14px;
  opacity: 0.7;
}

.code-block {
  background: rgba(0, 0, 0, 0.3);
  border-radius: 8px;
  padding: 12px;
  font-size: 12px;
  overflow-x: auto;
  font-family: monospace;
}

.loading {
  display: flex;
  justify-content: center;
  padding: 60px;
}

.loader {
  width: 24px;
  height: 24px;
  border: 2px solid var(--color-primary);
  border-top-color: transparent;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
