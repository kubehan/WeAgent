import type { ToolDefinition, StreamEvent } from '@/types'

const BASE_URL = '/api'

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}`)
  return res.json()
}

export const api = {
  chat(message: string, sessionId?: string) {
    return request<{ session_id: string; reply: string }>('/chat', {
      method: 'POST',
      body: JSON.stringify({ message, session_id: sessionId }),
    })
  },

  chatStream(message: string, sessionId?: string): EventSource {
    const params = new URLSearchParams({ message })
    if (sessionId) params.set('session_id', sessionId)
    return new EventSource(`${BASE_URL}/chat/stream?${params}`)
  },

  getTools() {
    return request<ToolDefinition[]>('/tools')
  },

  getSessions() {
    return request<{ sessions: string[]; count: number }>('/sessions')
  },

  deleteSession(sessionId: string) {
    return request('/sessions', {
      method: 'DELETE',
      body: JSON.stringify({ session_id: sessionId }),
    })
  },

  health() {
    return request<{ status: string }>('/health')
  },
}

export function createChatWebSocket(): WebSocket {
  const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${protocol}//${location.host}/ws`
  return new WebSocket(wsUrl)
}
