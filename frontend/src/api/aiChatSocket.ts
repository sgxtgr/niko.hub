import { ref } from 'vue'

export interface ChatMessage {
  role: 'ai' | 'user'
  text: string
}

export type WsStatus = 'disconnected' | 'connecting' | 'connected' | 'error'

const DEFAULT_WS_URL = import.meta.env.VITE_WS_URL || 'wss://localhost:8000/ws/ai-chat'
const MAX_RECONNECT_ATTEMPTS = 3

export function useAiChatSocket() {
  const status = ref<WsStatus>('disconnected')
  const isThinking = ref(false)
  const messages = ref<ChatMessage[]>([
    { role: 'ai', text: 'Привет! Какой у тебя вопрос по заданию?' }
  ])

  let socket: WebSocket | null = null
  let reconnectAttempts = 0
  let reconnectTimer: number | null = null

  function connect() {
    if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) {
      return
    }

    status.value = 'connecting'

    const token = localStorage.getItem('niko_access_token')
    const url = token ? `${DEFAULT_WS_URL}?token=${encodeURIComponent(token)}` : DEFAULT_WS_URL

    try {
      socket = new WebSocket(url)

      socket.onopen = () => {
        status.value = 'connected'
        reconnectAttempts = 0
      }

      socket.onmessage = (event: MessageEvent) => {
        isThinking.value = false
        try {
          const payload = JSON.parse(event.data)
          const replyText = payload.text || payload.message || String(event.data)
          messages.value.push({ role: 'ai', text: replyText })
        } catch {
          messages.value.push({ role: 'ai', text: String(event.data) })
        }
      }

      socket.onerror = () => {
        status.value = 'error'
      }

      socket.onclose = () => {
        status.value = 'disconnected'
        socket = null
        scheduleReconnect()
      }
    } catch {
      status.value = 'error'
    }
  }

  function scheduleReconnect() {
    if (reconnectAttempts >= MAX_RECONNECT_ATTEMPTS) return
    reconnectAttempts++
    const delay = 1000 * reconnectAttempts
    reconnectTimer = window.setTimeout(() => {
      connect()
    }, delay)
  }

  function sendMessage(text: string, questionId?: string) {
    const cleanText = text.trim()
    if (!cleanText) return

    messages.value.push({ role: 'user', text: cleanText })
    isThinking.value = true

    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(
        JSON.stringify({
          type: 'user_message',
          questionId: questionId || null,
          text: cleanText
        })
      )
    } else {
      // Безопасный фоллбэк, пока WSS-бэкенд не запущен локально
      window.setTimeout(() => {
        isThinking.value = false
        messages.value.push({
          role: 'ai',
          text: 'Обрати внимание на текст в левой колонке: ответ напрямую связан с главной мыслью абзаца. (Офлайн-режим: WSS-сервер недоступен)'
        })
      }, 800)
    }
  }

  function disconnect() {
    if (reconnectTimer !== null) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    reconnectAttempts = MAX_RECONNECT_ATTEMPTS
    if (socket) {
      socket.close()
      socket = null
    }
    status.value = 'disconnected'
  }

  return {
    status,
    messages,
    isThinking,
    connect,
    sendMessage,
    disconnect
  }
}