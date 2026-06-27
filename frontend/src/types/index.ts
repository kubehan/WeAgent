export interface ToolDefinition {
  name: string
  description: string
  parameters: Record<string, any>
}

export interface StreamEvent {
  type: 'thinking' | 'tool_call' | 'tool_result' | 'message' | 'error' | 'done'
  content?: string
  done?: boolean
  error?: string
}

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  timestamp: number
  thinking?: string
  tools?: ToolCallInfo[]
}

export interface ToolCallInfo {
  name: string
  result?: string
}

export interface Session {
  id: string
  messages: ChatMessage[]
  createdAt: number
}

export interface User {
  id: string
  name: string
  avatar?: string
  role: 'admin' | 'user'
}

export interface ThemeConfig {
  name: string
  label: string
  primary: string
  background: string
  surface: string
  text: string
  accent: string
}
