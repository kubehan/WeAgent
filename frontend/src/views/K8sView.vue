<script setup lang="ts">
import { ref, onMounted } from 'vue'

interface Cluster {
  id: number
  name: string
  api_endpoint: string
  kube_config: string
  auth_type: string
  token: string
  is_default: boolean
  status: string
}

interface Pod {
  name: string
  namespace: string
  status: string
  node: string
  ip: string
  created_at: string
}

interface Deployment {
  name: string
  namespace: string
  replicas: number
  available: number
  created_at: string
}

interface Service {
  name: string
  namespace: string
  type: string
  cluster_ip: string
  ports: string
  created_at: string
}

interface Node {
  name: string
  status: string
  role: string
  version: string
  cpu: string
  memory: string
  created_at: string
}

const clusters = ref<Cluster[]>([])
const loading = ref(true)
const showAdd = ref(false)
const form = ref({ name: '', api_endpoint: '', kube_config: '', auth_type: 'config', token: '' })
const selectedCluster = ref<number>(0)
const activeTab = ref<'pods' | 'deployments' | 'services' | 'nodes'>('pods')
const pods = ref<Pod[]>([])
const deployments = ref<Deployment[]>([])
const services = ref<Service[]>([])
const nodes = ref<Node[]>([])
const namespace = ref('default')
const resourceLoading = ref(false)

async function fetchClusters() {
  try {
    const res = await fetch('/api/k8s/clusters')
    clusters.value = await res.json()
    if (clusters.value.length > 0 && !selectedCluster.value) {
      selectedCluster.value = clusters.value[0].id
      fetchResources()
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

async function addCluster() {
  try {
    await fetch('/api/k8s/clusters', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form.value),
    })
    showAdd.value = false
    form.value = { name: '', api_endpoint: '', kube_config: '', auth_type: 'config', token: '' }
    fetchClusters()
  } catch (e) {
    console.error(e)
  }
}

async function deleteCluster(id: number) {
  if (!confirm('确定删除？')) return
  try {
    await fetch(`/api/k8s/clusters/${id}`, { method: 'DELETE' })
    fetchClusters()
  } catch (e) {
    console.error(e)
  }
}

async function testCluster(id: number) {
  try {
    const res = await fetch(`/api/k8s/clusters/${id}/test`)
    const data = await res.json()
    alert(data.status === 'ok' ? '连接成功' : '连接失败')
  } catch (e) {
    alert('连接失败')
  }
}

async function fetchResources() {
  if (!selectedCluster.value) return
  resourceLoading.value = true
  try {
    const base = `/api/k8s/${activeTab.value}?cluster_id=${selectedCluster.value}&namespace=${namespace.value}`
    const res = await fetch(base)
    const data = await res.json()
    if (activeTab.value === 'pods') pods.value = data
    else if (activeTab.value === 'deployments') deployments.value = data
    else if (activeTab.value === 'services') services.value = data
    else if (activeTab.value === 'nodes') nodes.value = data
  } catch (e) {
    console.error(e)
  } finally {
    resourceLoading.value = false
  }
}

function switchTab(tab: 'pods' | 'deployments' | 'services' | 'nodes') {
  activeTab.value = tab
  fetchResources()
}

const statusColor = (s: string) => {
  switch (s) {
    case 'Running': case 'ready': return '#4caf50'
    case 'Pending': case 'pending': return '#ff9800'
    case 'Succeeded': case 'succeeded': return '#2196f3'
    case 'Failed': case 'failed': return '#f44336'
    default: return '#9e9e9e'
  }
}

onMounted(fetchClusters)
</script>

<template>
  <div class="k8s-view">
    <div class="page-header">
      <div>
        <h1>Kubernetes 集群</h1>
        <p>管理 K8s 集群连接与资源查看</p>
      </div>
      <button class="add-btn" @click="showAdd = true">+ 添加集群</button>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <div v-else class="cluster-list">
      <div v-for="c in clusters" :key="c.id" :class="['cluster-card', { active: selectedCluster === c.id }]" @click="selectedCluster = c.id; fetchResources()">
        <div class="cluster-info">
          <span class="cluster-icon">☸</span>
          <div>
            <h4>{{ c.name }}</h4>
            <span class="cluster-url">{{ c.api_endpoint || 'kubeconfig' }}</span>
          </div>
        </div>
        <div class="cluster-meta">
          <span :class="['status-badge', c.status]">{{ c.status }}</span>
          <button class="action-btn" @click.stop="testCluster(c.id)">测试</button>
          <button class="action-btn danger" @click.stop="deleteCluster(c.id)">删除</button>
        </div>
      </div>
    </div>

    <div v-if="selectedCluster && clusters.length > 0" class="resource-section">
      <div class="resource-header">
        <div class="tabs">
          <button :class="['tab', { active: activeTab === 'pods' }]" @click="switchTab('pods')">Pods</button>
          <button :class="['tab', { active: activeTab === 'deployments' }]" @click="switchTab('deployments')">Deployments</button>
          <button :class="['tab', { active: activeTab === 'services' }]" @click="switchTab('services')">Services</button>
          <button :class="['tab', { active: activeTab === 'nodes' }]" @click="switchTab('nodes')">Nodes</button>
        </div>
        <div v-if="activeTab !== 'nodes'" class="ns-filter">
          <input v-model="namespace" class="ns-input" placeholder="namespace" @change="fetchResources" />
        </div>
      </div>

      <div v-if="resourceLoading" class="loading">加载中...</div>

      <!-- Pods -->
      <div v-else-if="activeTab === 'pods'" class="resource-table">
        <div class="table-header">
          <span>名称</span><span>命名空间</span><span>状态</span><span>节点</span><span>IP</span><span>创建时间</span>
        </div>
        <div v-for="pod in pods" :key="pod.name" class="table-row">
          <span class="cell-name">{{ pod.name }}</span>
          <span>{{ pod.namespace }}</span>
          <span><span class="status-dot" :style="{ background: statusColor(pod.status) }"></span>{{ pod.status }}</span>
          <span>{{ pod.node }}</span>
          <span>{{ pod.ip }}</span>
          <span class="cell-time">{{ new Date(pod.created_at).toLocaleString() }}</span>
        </div>
        <div v-if="pods.length === 0" class="empty">暂无数据</div>
      </div>

      <!-- Deployments -->
      <div v-else-if="activeTab === 'deployments'" class="resource-table">
        <div class="table-header">
          <span>名称</span><span>命名空间</span><span>副本数</span><span>可用</span><span>创建时间</span>
        </div>
        <div v-for="dep in deployments" :key="dep.name" class="table-row">
          <span class="cell-name">{{ dep.name }}</span>
          <span>{{ dep.namespace }}</span>
          <span>{{ dep.replicas }}</span>
          <span :style="{ color: dep.available === dep.replicas ? '#4caf50' : '#ff9800' }">{{ dep.available }}</span>
          <span class="cell-time">{{ new Date(dep.created_at).toLocaleString() }}</span>
        </div>
        <div v-if="deployments.length === 0" class="empty">暂无数据</div>
      </div>

      <!-- Services -->
      <div v-else-if="activeTab === 'services'" class="resource-table">
        <div class="table-header">
          <span>名称</span><span>命名空间</span><span>类型</span><span>ClusterIP</span><span>端口</span><span>创建时间</span>
        </div>
        <div v-for="svc in services" :key="svc.name" class="table-row">
          <span class="cell-name">{{ svc.name }}</span>
          <span>{{ svc.namespace }}</span>
          <span>{{ svc.type }}</span>
          <span>{{ svc.cluster_ip }}</span>
          <span>{{ svc.ports }}</span>
          <span class="cell-time">{{ new Date(svc.created_at).toLocaleString() }}</span>
        </div>
        <div v-if="services.length === 0" class="empty">暂无数据</div>
      </div>

      <!-- Nodes -->
      <div v-else-if="activeTab === 'nodes'" class="resource-table">
        <div class="table-header">
          <span>名称</span><span>状态</span><span>角色</span><span>版本</span><span>CPU</span><span>内存</span><span>创建时间</span>
        </div>
        <div v-for="node in nodes" :key="node.name" class="table-row">
          <span class="cell-name">{{ node.name }}</span>
          <span><span class="status-dot" :style="{ background: statusColor(node.status) }"></span>{{ node.status }}</span>
          <span>{{ node.role }}</span>
          <span>{{ node.version }}</span>
          <span>{{ node.cpu }}</span>
          <span>{{ node.memory }}</span>
          <span class="cell-time">{{ new Date(node.created_at).toLocaleString() }}</span>
        </div>
        <div v-if="nodes.length === 0" class="empty">暂无数据</div>
      </div>
    </div>

    <div v-if="showAdd" class="modal-overlay" @click="showAdd = false">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h2>添加集群</h2>
          <button class="close-btn" @click="showAdd = false">✕</button>
        </div>
        <div class="modal-body">
          <input v-model="form.name" class="input" placeholder="集群名称" />
          <select v-model="form.auth_type" class="input">
            <option value="config">KubeConfig 认证</option>
            <option value="token">Token 认证</option>
          </select>
          <textarea v-if="form.auth_type === 'config'" v-model="form.kube_config" class="textarea" placeholder="粘贴 kubeconfig 内容" rows="6"></textarea>
          <template v-if="form.auth_type === 'token'">
            <input v-model="form.api_endpoint" class="input" placeholder="API Server 地址" />
            <input v-model="form.token" class="input" placeholder="Token" />
          </template>
          <button class="submit-btn" @click="addCluster">确认添加</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.k8s-view { padding: 32px; height: 100%; overflow-y: auto; }
.page-header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 24px; }
.page-header h1 { font-size: 24px; font-weight: 700; margin: 0; }
.page-header p { opacity: 0.5; margin-top: 8px; font-size: 14px; }
.add-btn { padding: 8px 16px; background: linear-gradient(135deg, var(--color-primary), var(--color-accent)); border: none; border-radius: 8px; color: #fff; font-size: 14px; cursor: pointer; }

.cluster-list { display: flex; flex-direction: column; gap: 8px; margin-bottom: 24px; }
.cluster-card {
  display: flex; justify-content: space-between; align-items: center;
  padding: 14px 18px; background: var(--color-surface); border: 1px solid rgba(255,255,255,0.05); border-radius: 10px; cursor: pointer; transition: all 0.2s;
}
.cluster-card:hover { border-color: var(--color-primary); }
.cluster-card.active { border-color: var(--color-primary); background: rgba(0,245,255,0.05); }
.cluster-info { display: flex; align-items: center; gap: 12px; }
.cluster-icon { font-size: 24px; }
.cluster-info h4 { margin: 0; font-size: 15px; }
.cluster-url { font-size: 12px; opacity: 0.4; }
.cluster-meta { display: flex; align-items: center; gap: 8px; }
.status-badge { padding: 3px 10px; border-radius: 12px; font-size: 11px; font-weight: 600; }
.status-badge.connected { background: rgba(76,175,80,0.1); color: #4caf50; }
.status-badge.error { background: rgba(244,67,54,0.1); color: #f44336; }
.status-badge.unknown { background: rgba(158,158,158,0.1); color: #9e9e9e; }
.action-btn { padding: 6px 12px; background: transparent; border: 1px solid rgba(255,255,255,0.1); border-radius: 6px; color: var(--color-text); font-size: 12px; cursor: pointer; }
.action-btn.danger { color: #f44336; border-color: rgba(244,67,54,0.3); }

.resource-section { background: var(--color-surface); border: 1px solid rgba(255,255,255,0.05); border-radius: 12px; overflow: hidden; }
.resource-header { display: flex; justify-content: space-between; align-items: center; padding: 14px 18px; border-bottom: 1px solid rgba(255,255,255,0.05); }
.tabs { display: flex; gap: 4px; }
.tab { padding: 6px 14px; background: transparent; border: none; border-radius: 6px; color: var(--color-text); cursor: pointer; font-size: 13px; opacity: 0.5; }
.tab:hover { opacity: 0.8; }
.tab.active { opacity: 1; background: rgba(255,255,255,0.05); }
.ns-input { padding: 6px 10px; background: rgba(0,0,0,0.3); border: 1px solid rgba(255,255,255,0.1); border-radius: 6px; color: var(--color-text); font-size: 12px; outline: none; width: 120px; }

.resource-table { padding: 0; }
.table-header { display: grid; grid-template-columns: 2fr 1fr 1fr 1fr 1fr 1.5fr; padding: 10px 18px; font-size: 11px; text-transform: uppercase; opacity: 0.4; letter-spacing: 0.5px; border-bottom: 1px solid rgba(255,255,255,0.03); }
.table-row { display: grid; grid-template-columns: 2fr 1fr 1fr 1fr 1fr 1.5fr; padding: 10px 18px; font-size: 13px; border-bottom: 1px solid rgba(255,255,255,0.02); align-items: center; }
.table-row:hover { background: rgba(255,255,255,0.02); }
.cell-name { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.cell-time { font-size: 11px; opacity: 0.5; }
.status-dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 6px; }
.empty { padding: 30px; text-align: center; opacity: 0.3; font-size: 14px; }
.loading { padding: 40px; text-align: center; opacity: 0.5; }

.modal-overlay { position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.6); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal-content { background: var(--color-surface); border: 1px solid rgba(255,255,255,0.1); border-radius: 16px; padding: 24px; max-width: 500px; width: 90%; }
.modal-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.modal-header h2 { margin: 0; }
.close-btn { background: transparent; border: none; color: var(--color-text); cursor: pointer; font-size: 18px; opacity: 0.5; }
.modal-body { display: flex; flex-direction: column; gap: 12px; }
.input, .textarea { width: 100%; padding: 10px 14px; background: rgba(0,0,0,0.3); border: 1px solid rgba(255,255,255,0.1); border-radius: 8px; color: var(--color-text); font-size: 14px; outline: none; box-sizing: border-box; }
.textarea { resize: vertical; font-family: monospace; }
.input:focus, .textarea:focus { border-color: var(--color-primary); }
.submit-btn { padding: 10px; background: linear-gradient(135deg, var(--color-primary), var(--color-accent)); border: none; border-radius: 8px; color: #fff; font-size: 14px; cursor: pointer; }
</style>
