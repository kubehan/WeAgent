<script setup lang="ts">
import { ref } from 'vue'
import type { User } from '@/types'

const users = ref<User[]>([
  { id: 'admin', name: '管理员', role: 'admin' },
])

const showAddDialog = ref(false)
const newUserName = ref('')

function addUser() {
  if (!newUserName.value.trim()) return
  users.value.push({
    id: `user_${Date.now()}`,
    name: newUserName.value,
    role: 'user',
  })
  newUserName.value = ''
  showAddDialog.value = false
}

function removeUser(id: string) {
  users.value = users.value.filter(u => u.id !== id)
}
</script>

<template>
  <div class="users-view">
    <div class="page-header">
      <h1>用户管理</h1>
      <p>管理系统用户和权限</p>
    </div>

    <div class="users-table">
      <div class="table-header">
        <span class="col-id">ID</span>
        <span class="col-name">名称</span>
        <span class="col-role">角色</span>
        <span class="col-actions">操作</span>
      </div>

      <div v-for="user in users" :key="user.id" class="table-row">
        <span class="col-id">{{ user.id }}</span>
        <span class="col-name">
          <span class="user-avatar">{{ user.name[0] }}</span>
          {{ user.name }}
        </span>
        <span class="col-role">
          <span :class="['role-badge', user.role]">
            {{ user.role === 'admin' ? '管理员' : '用户' }}
          </span>
        </span>
        <span class="col-actions">
          <button
            v-if="user.id !== 'admin'"
            class="action-btn danger"
            @click="removeUser(user.id)"
          >
            删除
          </button>
        </span>
      </div>
    </div>

    <button class="add-user-btn" @click="showAddDialog = true">
      <span>+</span> 添加用户
    </button>

    <div v-if="showAddDialog" class="modal-overlay" @click="showAddDialog = false">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h2>添加用户</h2>
          <button class="close-btn" @click="showAddDialog = false">✕</button>
        </div>
        <div class="modal-body">
          <input
            v-model="newUserName"
            class="input"
            placeholder="输入用户名称"
            @keydown.enter="addUser"
          />
          <button class="submit-btn" @click="addUser">确认添加</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.users-view {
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

.users-table {
  background: var(--color-surface);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 12px;
  overflow: hidden;
  margin-bottom: 20px;
}

.table-header,
.table-row {
  display: grid;
  grid-template-columns: 120px 1fr 100px 80px;
  padding: 12px 20px;
  align-items: center;
  font-size: 14px;
}

.table-header {
  background: rgba(255, 255, 255, 0.03);
  font-weight: 600;
  opacity: 0.6;
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.table-row {
  border-top: 1px solid rgba(255, 255, 255, 0.03);
}

.table-row:hover {
  background: rgba(255, 255, 255, 0.02);
}

.user-avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  background: var(--color-primary);
  border-radius: 50%;
  font-size: 12px;
  font-weight: 700;
  margin-right: 8px;
}

.col-name {
  display: flex;
  align-items: center;
}

.role-badge {
  padding: 3px 10px;
  border-radius: 20px;
  font-size: 11px;
  font-weight: 600;
}

.role-badge.admin {
  background: rgba(79, 195, 247, 0.1);
  color: #4fc3f7;
}

.role-badge.user {
  background: rgba(0, 255, 65, 0.1);
  color: #00ff41;
}

.action-btn {
  padding: 4px 10px;
  border: none;
  border-radius: 6px;
  font-size: 12px;
  cursor: pointer;
  background: transparent;
  color: var(--color-text);
  opacity: 0.5;
}

.action-btn.danger {
  color: #ff5252;
}

.action-btn.danger:hover {
  opacity: 1;
  background: rgba(255, 82, 82, 0.1);
}

.add-user-btn {
  padding: 10px 20px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  border: none;
  border-radius: 8px;
  color: #fff;
  font-size: 14px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
}

.add-user-btn:hover {
  opacity: 0.9;
}

.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: var(--color-surface);
  border: 1px solid rgba(255,255,255,0.1);
  border-radius: 16px;
  padding: 24px;
  max-width: 400px;
  width: 90%;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.modal-header h2 {
  margin: 0;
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

.modal-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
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

.input:focus {
  border-color: var(--color-primary);
}

.submit-btn {
  padding: 10px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  border: none;
  border-radius: 8px;
  color: #fff;
  font-size: 14px;
  cursor: pointer;
}

.submit-btn:hover { opacity: 0.9; }
</style>
