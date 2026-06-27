<script setup lang="ts">
import { ref, nextTick, onMounted } from 'vue'
import { useChatStore } from '@/stores/chat'
import ChatMessage from '@/components/ChatMessage.vue'

const chat = useChatStore()
const inputText = ref('')
const messagesContainer = ref<HTMLElement | null>(null)
const inputRef = ref<HTMLTextAreaElement | null>(null)

async function send() {
  const text = inputText.value.trim()
  if (!text) return

  inputText.value = ''
  await chat.sendMessage(text)
  scrollToBottom()
}

function scrollToBottom() {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    send()
  }
}

onMounted(() => {
  inputRef.value?.focus()
})
</script>

<template>
  <div class="chat-view">
    <div ref="messagesContainer" class="messages-container">
      <div v-if="chat.messages.length === 0" class="welcome">
        <div class="welcome-icon">⚡</div>
        <h1>WeAgent AI 助手</h1>
        <p class="welcome-subtitle">企业微信智能机器人管理平台</p>
        <div class="feature-list">
          <div class="feature-item">
            <span class="feature-icon">🤖</span>
            <span>智能对话 · 多模型支持</span>
          </div>
          <div class="feature-item">
            <span class="feature-icon">🔧</span>
            <span>工具扩展 · 灵活编排</span>
          </div>
          <div class="feature-item">
            <span class="feature-icon">🔗</span>
            <span>企业微信 · 无缝集成</span>
          </div>
          <div class="feature-item">
            <span class="feature-icon">🎨</span>
            <span>科技主题 · 个性定制</span>
          </div>
        </div>
      </div>

      <div v-for="msg in chat.messages" :key="msg.id" class="message-wrapper">
        <ChatMessage :message="msg" />
      </div>

      <div v-if="chat.isLoading" class="loading-indicator">
        <span class="dot-pulse"></span>
      </div>
    </div>

    <div class="input-container">
      <div class="input-wrapper">
        <textarea
          ref="inputRef"
          v-model="inputText"
          class="chat-input"
          placeholder="输入消息，按 Enter 发送..."
          :disabled="chat.isLoading"
          @keydown="handleKeydown"
          rows="1"
        ></textarea>
        <button
          class="send-btn"
          :disabled="!inputText.trim() || chat.isLoading"
          @click="send"
        >
          <span>➤</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.chat-view {
  display: flex;
  flex-direction: column;
  height: 100%;
  position: relative;
}

.messages-container {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.messages-container::-webkit-scrollbar {
  width: 6px;
}

.messages-container::-webkit-scrollbar-track {
  background: transparent;
}

.messages-container::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.1);
  border-radius: 3px;
}

.welcome {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  flex: 1;
  text-align: center;
  gap: 12px;
}

.welcome-icon {
  font-size: 64px;
  margin-bottom: 8px;
}

.welcome h1 {
  font-size: 28px;
  font-weight: 700;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.welcome-subtitle {
  opacity: 0.5;
  font-size: 16px;
}

.feature-list {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-top: 24px;
  max-width: 400px;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: var(--color-surface);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 12px;
  font-size: 14px;
  opacity: 0.8;
}

.feature-icon {
  font-size: 18px;
}

.input-container {
  padding: 16px 24px;
  background: var(--color-background);
  border-top: 1px solid rgba(255, 255, 255, 0.05);
}

.input-wrapper {
  display: flex;
  gap: 12px;
  align-items: flex-end;
  max-width: 800px;
  margin: 0 auto;
}

.chat-input {
  flex: 1;
  padding: 12px 16px;
  background: var(--color-surface);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  color: var(--color-text);
  font-size: 14px;
  line-height: 1.5;
  resize: none;
  outline: none;
  min-height: 48px;
  max-height: 150px;
  transition: border-color 0.2s;
}

.chat-input:focus {
  border-color: var(--color-primary);
}

.chat-input::placeholder {
  opacity: 0.4;
}

.send-btn {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  border: none;
  border-radius: 12px;
  color: #fff;
  font-size: 18px;
  cursor: pointer;
  transition: opacity 0.2s;
  flex-shrink: 0;
}

.send-btn:hover:not(:disabled) {
  opacity: 0.9;
}

.send-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}

.loading-indicator {
  display: flex;
  justify-content: center;
  padding: 16px;
}

.dot-pulse {
  width: 8px;
  height: 8px;
  background: var(--color-primary);
  border-radius: 50%;
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.3; transform: scale(0.8); }
}
</style>
