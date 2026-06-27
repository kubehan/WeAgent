<script setup lang="ts">
import { ref, computed } from 'vue'
import type { ChatMessage } from '@/types'

const props = defineProps<{
  message: ChatMessage
}>()

const isThinking = computed(() => {
  return props.message.thinking && props.message.thinking.length > 0
})

const hasTools = computed(() => {
  return props.message.tools && props.message.tools.length > 0
})

const showDetails = ref(false)
</script>

<template>
  <div :class="['message', message.role]">
    <div class="avatar">
      {{ message.role === 'user' ? '👤' : '🤖' }}
    </div>
    <div class="message-content">
      <div class="message-text" v-if="message.content">
        <div class="text-content">{{ message.content }}</div>
      </div>

      <div v-if="isThinking && !message.content" class="thinking-animation">
        <span class="thinking-dot"></span>
        <span class="thinking-dot"></span>
        <span class="thinking-dot"></span>
      </div>

      <div v-if="isThinking" class="thinking-section">
        <button class="toggle-btn" @click="showDetails = !showDetails">
          {{ showDetails ? '收起' : '展开' }}思考过程
          <span class="arrow" :class="{ open: showDetails }">▸</span>
        </button>
        <div v-if="showDetails" class="thinking-content">
          {{ message.thinking }}
        </div>
      </div>

      <div v-if="hasTools && showDetails" class="tools-section">
        <div v-for="(tool, idx) in message.tools" :key="idx" class="tool-call">
          <div class="tool-name">🔧 {{ tool.name }}</div>
          <div v-if="tool.result" class="tool-result">{{ tool.result }}</div>
        </div>
      </div>

      <div class="timestamp">{{ new Date(message.timestamp).toLocaleTimeString() }}</div>
    </div>
  </div>
</template>

<style scoped>
.message {
  display: flex;
  gap: 12px;
  max-width: 800px;
  margin: 0 auto;
  width: 100%;
}

.message.user {
  flex-direction: row-reverse;
}

.avatar {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-surface);
  border-radius: 50%;
  font-size: 18px;
  flex-shrink: 0;
}

.message-content {
  max-width: 70%;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.message.user .message-content {
  align-items: flex-end;
}

.message-text {
  padding: 12px 16px;
  border-radius: 16px;
  line-height: 1.6;
  font-size: 14px;
}

.message.assistant .message-text {
  background: var(--color-surface);
  border: 1px solid rgba(255, 255, 255, 0.05);
}

.message.user .message-text {
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  color: #fff;
}

.text-content {
  white-space: pre-wrap;
  word-break: break-word;
}

.thinking-animation {
  display: flex;
  gap: 4px;
  padding: 12px 16px;
  background: var(--color-surface);
  border-radius: 16px;
  align-items: center;
}

.thinking-dot {
  width: 6px;
  height: 6px;
  background: var(--color-primary);
  border-radius: 50%;
  animation: bounce 1.4s infinite ease-in-out;
}

.thinking-dot:nth-child(2) { animation-delay: 0.16s; }
.thinking-dot:nth-child(3) { animation-delay: 0.32s; }

@keyframes bounce {
  0%, 80%, 100% { transform: scale(0); }
  40% { transform: scale(1); }
}

.thinking-section {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.toggle-btn {
  background: transparent;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 6px;
  padding: 4px 10px;
  color: var(--color-text);
  opacity: 0.5;
  font-size: 12px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 4px;
}

.toggle-btn:hover {
  opacity: 0.8;
}

.arrow {
  transition: transform 0.2s;
}

.arrow.open {
  transform: rotate(90deg);
}

.thinking-content {
  padding: 8px 12px;
  background: rgba(255, 255, 255, 0.02);
  border-radius: 8px;
  font-size: 12px;
  opacity: 0.6;
  font-family: monospace;
  white-space: pre-wrap;
  max-height: 200px;
  overflow-y: auto;
}

.tools-section {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.tool-call {
  padding: 8px 12px;
  background: rgba(255, 255, 255, 0.02);
  border-radius: 8px;
  font-size: 12px;
}

.tool-name {
  color: var(--color-primary);
  margin-bottom: 4px;
}

.tool-result {
  opacity: 0.6;
  font-family: monospace;
  font-size: 11px;
}

.timestamp {
  font-size: 11px;
  opacity: 0.3;
  padding: 0 4px;
}

.message.user .timestamp {
  text-align: right;
}
</style>
