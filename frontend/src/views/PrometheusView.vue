<script setup lang="ts">
import { ref, onMounted } from 'vue'

interface PromSource {
  id: number
  name: string
  url: string
  username: string
  password: string
  is_default: boolean
}

const sources = ref<PromSource[]>([])
const loading = ref(true)
const showAdd = ref(false)
const form = ref({ name: '', url: '', username: '', password: '' })
const queryResult = ref('')
const queryInput = ref('')
const selectedSource = ref<number>(0)

async function fetchSources() {
  try {
    const res = await fetch('/api/prometheus/sources')
    sources.value = await res.json()
    if (sources.value.length > 0 && !selectedSource.value) {
      selectedSource.value = sources.value[0].id
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

async function addSource() {
  try {
    await fetch('/api/prometheus/sources', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form.value),
    })
    showAdd.value = false
    form.value = { name: '', url: '', username: '', password: '' }
    fetchSources()
  } catch (e) {
    console.error(e)
  }
}

async function deleteSource(id: number) {
  if (!confirm('确定删除？')) return
  try {
    await fetch(`/api/prometheus/sources/${id}`, { method: 'DELETE' })
    fetchSources()
  } catch (e) {
    console.error(e)
  }
}

async function testSource(id: number) {
  try {
    const res = await fetch(`/api/prometheus/sources/${id}/test`)
    const data = await res.json()
    alert(data.status === 'ok' ? '连接成功' : '连接失败')
  } catch (e) {
    alert('连接失败')
  }
}

async function executeQuery() {
  if (!selectedSource.value || !queryInput.value) return
  try {
    const res = await fetch(`/api/prometheus/query?source_id=${selectedSource.value}&query=${encodeURIComponent(queryInput.value)}`)
    const data = await res.json()
    queryResult.value = JSON.stringify(data, null, 2)
  } catch (e) {
    queryResult.value = `Error: ${e}`
  }
}

onMounted(fetchSources)
</script>

<template>
  <div class="prom-view">
    <div class="page-header">
      <div>
        <h1>Prometheus 数据源</h1>
        <p>管理 Prometheus 数据源连接与指标查询</p>
      </div>
      <button class="add-btn" @click="showAdd = true">+ 添加数据源</button>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <div v-else class="source-list">
      <div v-for="src in sources" :key="src.id" class="source-card">
        <div class="source-info">
          <span class="source-icon">📊</span>
          <div>
            <h4>{{ src.name }}</h4>
            <span class="source-url">{{ src.url }}</span>
          </div>
        </div>
        <div class="source-actions">
          <button class="action-btn" @click="testSource(src.id)">测试</button>
          <button class="action-btn danger" @click="deleteSource(src.id)">删除</button>
        </div>
      </div>
    </div>

    <div class="query-section">
      <h3>指标查询</h3>
      <div class="query-bar">
        <select v-model.number="selectedSource" class="select">
          <option v-for="src in sources" :key="src.id" :value="src.id">{{ src.name }}</option>
        </select>
        <input v-model="queryInput" class="query-input" placeholder="PromQL 查询语句，如: up" @keydown.enter="executeQuery" />
        <button class="query-btn" @click="executeQuery">查询</button>
      </div>
      <pre v-if="queryResult" class="query-result">{{ queryResult }}</pre>
    </div>

    <div v-if="showAdd" class="modal-overlay" @click="showAdd = false">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h2>添加数据源</h2>
          <button class="close-btn" @click="showAdd = false">✕</button>
        </div>
        <div class="modal-body">
          <input v-model="form.name" class="input" placeholder="名称" />
          <input v-model="form.url" class="input" placeholder="URL (如 http://prometheus:9090)" />
          <input v-model="form.username" class="input" placeholder="用户名 (可选)" />
          <input v-model="form.password" class="input" type="password" placeholder="密码 (可选)" />
          <button class="submit-btn" @click="addSource">确认添加</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.prom-view { padding: 32px; height: 100%; overflow-y: auto; }
.page-header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 24px; }
.page-header h1 { font-size: 24px; font-weight: 700; margin: 0; }
.page-header p { opacity: 0.5; margin-top: 8px; font-size: 14px; }
.add-btn { padding: 8px 16px; background: linear-gradient(135deg, var(--color-primary), var(--color-accent)); border: none; border-radius: 8px; color: #fff; font-size: 14px; cursor: pointer; }

.source-list { display: flex; flex-direction: column; gap: 8px; margin-bottom: 24px; }
.source-card {
  display: flex; justify-content: space-between; align-items: center;
  padding: 14px 18px; background: var(--color-surface); border: 1px solid rgba(255,255,255,0.05); border-radius: 10px;
}
.source-info { display: flex; align-items: center; gap: 12px; }
.source-icon { font-size: 24px; }
.source-info h4 { margin: 0; font-size: 15px; }
.source-url { font-size: 12px; opacity: 0.4; font-family: monospace; }
.source-actions { display: flex; gap: 8px; }
.action-btn { padding: 6px 12px; background: transparent; border: 1px solid rgba(255,255,255,0.1); border-radius: 6px; color: var(--color-text); font-size: 12px; cursor: pointer; }
.action-btn.danger { color: #f44336; border-color: rgba(244,67,54,0.3); }

.query-section { background: var(--color-surface); border: 1px solid rgba(255,255,255,0.05); border-radius: 12px; padding: 20px; }
.query-section h3 { margin: 0 0 12px; font-size: 16px; }
.query-bar { display: flex; gap: 8px; }
.select { padding: 8px 12px; background: rgba(0,0,0,0.3); border: 1px solid rgba(255,255,255,0.1); border-radius: 8px; color: var(--color-text); font-size: 14px; outline: none; }
.query-input { flex: 1; padding: 8px 14px; background: rgba(0,0,0,0.3); border: 1px solid rgba(255,255,255,0.1); border-radius: 8px; color: var(--color-text); font-size: 14px; outline: none; font-family: monospace; }
.query-input:focus { border-color: var(--color-primary); }
.query-btn { padding: 8px 16px; background: var(--color-primary); border: none; border-radius: 8px; color: #000; font-weight: 600; cursor: pointer; }
.query-result { margin-top: 12px; padding: 12px; background: rgba(0,0,0,0.3); border-radius: 8px; font-size: 12px; max-height: 300px; overflow: auto; font-family: monospace; }
.loading { padding: 40px; text-align: center; opacity: 0.5; }

.modal-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.6); display: flex; align-items: center; justify-content: center; z-index: 1000;
}
.modal-content { background: var(--color-surface); border: 1px solid rgba(255,255,255,0.1); border-radius: 16px; padding: 24px; max-width: 450px; width: 90%; }
.modal-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.modal-header h2 { margin: 0; }
.close-btn { background: transparent; border: none; color: var(--color-text); cursor: pointer; font-size: 18px; opacity: 0.5; }
.modal-body { display: flex; flex-direction: column; gap: 12px; }
.input { width: 100%; padding: 10px 14px; background: rgba(0,0,0,0.3); border: 1px solid rgba(255,255,255,0.1); border-radius: 8px; color: var(--color-text); font-size: 14px; outline: none; box-sizing: border-box; }
.input:focus { border-color: var(--color-primary); }
.submit-btn { padding: 10px; background: linear-gradient(135deg, var(--color-primary), var(--color-accent)); border: none; border-radius: 8px; color: #fff; font-size: 14px; cursor: pointer; }
</style>
