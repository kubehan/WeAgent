import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { ChatMessage, StreamEvent } from '@/types'
import { api } from '@/api/client'

export const useChatStore = defineStore('chat', () => {
  const messages = ref<ChatMessage[]>([])
  const sessionId = ref('')
  const isLoading = ref(false)
  const currentThinking = ref('')
  const currentToolCalls = ref<{ name: string; result?: string }[]>([])

  const lastMessage = computed(() => messages.value[messages.value.length - 1])

  function generateId() {
    return `msg_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`
  }

  function addMessage(msg: ChatMessage) {
    messages.value.push(msg)
  }

  function updateLastMessage(content: string) {
    const last = messages.value[messages.value.length - 1]
    if (last && last.role === 'assistant') {
      last.content = content
    }
  }

  async function sendMessage(text: string) {
    if (!text.trim() || isLoading.value) return

    const userMsg: ChatMessage = {
      id: generateId(),
      role: 'user',
      content: text,
      timestamp: Date.now(),
    }
    addMessage(userMsg)

    const assistantMsg: ChatMessage = {
      id: generateId(),
      role: 'assistant',
      content: '',
      timestamp: Date.now(),
      thinking: '',
      tools: [],
    }
    addMessage(assistantMsg)

    isLoading.value = true
    currentThinking.value = ''
    currentToolCalls.value = []

    try {
      const ws = new WebSocket(`ws://${location.host}/ws`)
      ws.onopen = () => {
        ws.send(JSON.stringify({
          type: 'chat',
          message: text,
          session_id: sessionId.value,
        }))
      }

      ws.onmessage = (event) => {
        const data = JSON.parse(event.data)
        if (data.type === 'event') {
          const evt: StreamEvent = data.event
          switch (evt.type) {
            case 'thinking':
              assistantMsg.thinking = (assistantMsg.thinking || '') + evt.content
              break
            case 'tool_call':
              assistantMsg.tools = assistantMsg.tools || []
              assistantMsg.tools.push({ name: evt.content || '' })
              break
            case 'tool_result':
              const tools = assistantMsg.tools || []
              if (tools.length > 0) {
                tools[tools.length - 1].result = evt.content
              }
              break
            case 'message':
              assistantMsg.content = evt.content || ''
              break
            case 'done':
              if (data.session_id) {
                sessionId.value = data.session_id
              }
              ws.close()
              break
            case 'error':
              assistantMsg.content = `错误: ${evt.content}`
              ws.close()
              break
          }
        }
      }

      ws.onerror = () => {
        assistantMsg.content = '连接失败，请检查服务器状态'
      }

      ws.onclose = () => {
        isLoading.value = false
      }
    } catch (e) {
      assistantMsg.content = '发送失败，请稍后重试'
      isLoading.value = false
    }
  }

  function clearMessages() {
    messages.value = []
    sessionId.value = ''
    currentThinking.value = ''
    currentToolCalls.value = []
  }

  return {
    messages,
    sessionId,
    isLoading,
    currentThinking,
    currentToolCalls,
    lastMessage,
    sendMessage,
    clearMessages,
  }
})
