<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'

interface Issue {
  id: number
  title: string
  description: string
  reporter: string
  assignee: string
  status: string
  priority: string
  group_id: string
  created_at: string
  updated_at: string
  notified: boolean
}

const issues = ref<Issue[]>([])
const loading = ref(true)
const showCreate = ref(false)
const newIssue = ref({ title: '', description: '', reporter: '', priority: 'medium' })
const filterStatus = ref('')

const statusLabels: Record<string, string> = {
  open: '待处理',
  in_progress: '处理中',
  resolved: '已解决',
  closed: '已关闭',
}

const statusColors: Record<string, string> = {
  open: '#ff9800',
  in_progress: '#2196f3',
  resolved: '#4caf50',
  closed: '#9e9e9e',
}

const priorityLabels: Record<string, string> = {
  low: '低',
  medium: '中',
  high: '高',
  critical: '紧急',
}

const columns = computed(() => {
  const cols = ['open', 'in_progress', 'resolved', 'closed']
  return cols.map(s => ({
    status: s,
    label: statusLabels[s] || s,
    items: issues.value.filter(i => !filterStatus.value || i.status === filterStatus.value).filter(i => i.status === s),
  }))
})

async function fetchIssues() {
  try {
    const params = filterStatus.value ? `?status=${filterStatus.value}` : ''
    const res = await fetch(`/api/issues${params}`)
    issues.value = await res.json()
  } catch (e) {
    console.error('fetch issues failed', e)
  } finally {
    loading.value = false
  }
}

async function createIssue() {
  try {
    await fetch('/api/issues', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(newIssue.value),
    })
    showCreate.value = false
    newIssue.value = { title: '', description: '', reporter: '', priority: 'medium' }
    fetchIssues()
  } catch (e) {
    console.error('create issue failed', e)
  }
}

async function updateStatus(id: number, status: string) {
  try {
    await fetch(`/api/issues/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ status }),
    })
    fetchIssues()
  } catch (e) {
    console.error('update status failed', e)
  }
}

async function assignIssue(id: number) {
  const name = prompt('输入处理人名称:')
  if (!name) return
  try {
    await fetch(`/api/issues/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ assignee: name }),
    })
    fetchIssues()
  } catch (e) {
    console.error('assign failed', e)
  }
}

async function deleteIssue(id: number) {
  if (!confirm('确定删除此问题？')) return
  try {
    await fetch(`/api/issues/${id}`, { method: 'DELETE' })
    fetchIssues()
  } catch (e) {
    console.error('delete failed', e)
  }
}

const completedCount = computed(() => issues.value.filter(i => i.status === 'resolved' || i.status === 'closed').length)
const openCount = computed(() => issues.value.filter(i => i.status === 'open').length)

onMounted(fetchIssues)
</script>

<template>
  <div class="issues-view">
    <div class="page-header">
      <div>
        <h1>问题反馈</h1>
        <p>企业微信群反馈问题自动记录，支持分配与状态跟踪</p>
      </div>
      <div class="header-actions">
        <span class="stat-badge open">待处理: {{ openCount }}</span>
        <span class="stat-badge done">已完成: {{ completedCount }}</span>
        <button class="create-btn" @click="showCreate = true">+ 新建问题</button>
      </div>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <div v-else class="kanban-board">
      <div v-for="col in columns" :key="col.status" class="kanban-column">
        <div class="column-header">
          <span class="status-dot" :style="{ background: statusColors[col.status] }"></span>
          <span class="column-title">{{ col.label }}</span>
          <span class="column-count">{{ col.items.length }}</span>
        </div>

        <div class="column-body">
          <div v-for="issue in col.items" :key="issue.id" class="issue-card" draggable="true">
            <div class="card-header">
              <span class="issue-id">#{{ issue.id }}</span>
              <span :class="['priority-badge', issue.priority]">{{ priorityLabels[issue.priority] || issue.priority }}</span>
            </div>
            <h4 class="card-title">{{ issue.title }}</h4>
            <p v-if="issue.description" class="card-desc">{{ issue.description.slice(0, 60) }}{{ issue.description.length > 60 ? '...' : '' }}</p>
            <div class="card-meta">
              <span v-if="issue.reporter" class="meta-item">👤 {{ issue.reporter }}</span>
              <span v-if="issue.assignee" class="meta-item">➡️ {{ issue.assignee }}</span>
            </div>
            <div class="card-actions">
              <select
                :value="issue.status"
                class="status-select"
                @change="updateStatus(issue.id, ($event.target as HTMLSelectElement).value)"
              >
                <option v-for="(label, s) in statusLabels" :key="s" :value="s">{{ label }}</option>
              </select>
              <button class="small-btn" @click="assignIssue(issue.id)">分配</button>
              <button class="small-btn danger" @click="deleteIssue(issue.id)">删除</button>
            </div>
          </div>

          <div v-if="col.items.length === 0" class="empty-column">暂无</div>
        </div>
      </div>
    </div>

    <div v-if="showCreate" class="modal-overlay" @click="showCreate = false">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h2>新建问题</h2>
          <button class="close-btn" @click="showCreate = false">✕</button>
        </div>
        <div class="modal-body">
          <input v-model="newIssue.title" class="input" placeholder="问题标题" />
          <textarea v-model="newIssue.description" class="textarea" placeholder="问题描述" rows="4"></textarea>
          <input v-model="newIssue.reporter" class="input" placeholder="反馈人" />
          <select v-model="newIssue.priority" class="input">
            <option value="low">低优先级</option>
            <option value="medium">中优先级</option>
            <option value="high">高优先级</option>
            <option value="critical">紧急</option>
          </select>
          <button class="submit-btn" @click="createIssue">创建</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.issues-view {
  padding: 32px;
  height: 100%;
  overflow-y: auto;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
}

.page-header h1 { font-size: 24px; font-weight: 700; margin: 0; }
.page-header p { opacity: 0.5; margin-top: 8px; font-size: 14px; }

.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.stat-badge {
  padding: 6px 14px;
  border-radius: 20px;
  font-size: 13px;
  font-weight: 600;
}

.stat-badge.open { background: rgba(255, 152, 0, 0.1); color: #ff9800; }
.stat-badge.done { background: rgba(76, 175, 80, 0.1); color: #4caf50; }

.create-btn {
  padding: 8px 16px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  border: none;
  border-radius: 8px;
  color: #fff;
  font-size: 14px;
  cursor: pointer;
}

.kanban-board {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  min-height: 400px;
}

.kanban-column {
  background: var(--color-surface);
  border: 1px solid rgba(255,255,255,0.05);
  border-radius: 12px;
  display: flex;
  flex-direction: column;
}

.column-header {
  padding: 14px 16px;
  display: flex;
  align-items: center;
  gap: 8px;
  border-bottom: 1px solid rgba(255,255,255,0.05);
}

.status-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}

.column-title { font-size: 14px; font-weight: 600; flex: 1; }
.column-count {
  font-size: 12px;
  opacity: 0.5;
  background: rgba(255,255,255,0.05);
  padding: 2px 8px;
  border-radius: 10px;
}

.column-body {
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1;
}

.issue-card {
  background: rgba(0,0,0,0.2);
  border: 1px solid rgba(255,255,255,0.05);
  border-radius: 10px;
  padding: 12px;
  cursor: grab;
  transition: all 0.2s;
}

.issue-card:hover {
  border-color: var(--color-primary);
  transform: translateY(-1px);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.issue-id { font-size: 11px; opacity: 0.4; font-family: monospace; }

.priority-badge {
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 10px;
  font-weight: 600;
}

.priority-badge.low { background: rgba(158,158,158,0.1); color: #9e9e9e; }
.priority-badge.medium { background: rgba(33,150,243,0.1); color: #2196f3; }
.priority-badge.high { background: rgba(255,152,0,0.1); color: #ff9800; }
.priority-badge.critical { background: rgba(244,67,54,0.1); color: #f44336; }

.card-title { font-size: 14px; font-weight: 600; margin: 0 0 4px; }
.card-desc { font-size: 12px; opacity: 0.5; margin: 0 0 8px; }

.card-meta {
  display: flex;
  gap: 12px;
  font-size: 11px;
  opacity: 0.4;
  margin-bottom: 8px;
}

.card-actions {
  display: flex;
  gap: 6px;
}

.status-select {
  flex: 1;
  padding: 4px 8px;
  background: rgba(0,0,0,0.3);
  border: 1px solid rgba(255,255,255,0.1);
  border-radius: 6px;
  color: var(--color-text);
  font-size: 11px;
  outline: none;
}

.small-btn {
  padding: 4px 10px;
  background: transparent;
  border: 1px solid rgba(255,255,255,0.1);
  border-radius: 6px;
  color: var(--color-text);
  font-size: 11px;
  cursor: pointer;
}

.small-btn.danger { color: #f44336; border-color: rgba(244,67,54,0.3); }
.small-btn:hover { opacity: 0.8; }

.empty-column {
  text-align: center;
  padding: 30px;
  opacity: 0.3;
  font-size: 13px;
}

.loading { padding: 40px; text-align: center; opacity: 0.5; }

.modal-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.6);
  display: flex; align-items: center; justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: var(--color-surface);
  border: 1px solid rgba(255,255,255,0.1);
  border-radius: 16px;
  padding: 24px;
  max-width: 500px;
  width: 90%;
}

.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  margin-bottom: 16px;
}

.modal-header h2 { margin: 0; font-size: 18px; }
.close-btn { background: transparent; border: none; color: var(--color-text); font-size: 18px; cursor: pointer; opacity: 0.5; }
.close-btn:hover { opacity: 1; }

.modal-body {
  display: flex; flex-direction: column; gap: 12px;
}

.input, .textarea {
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

.textarea { resize: vertical; font-family: inherit; }
.input:focus, .textarea:focus { border-color: var(--color-primary); }

.submit-btn {
  padding: 10px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  border: none;
  border-radius: 8px;
  color: #fff;
  font-size: 14px;
  cursor: pointer;
}
</style>
