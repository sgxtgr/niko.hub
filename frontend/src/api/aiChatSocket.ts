import { ref } from 'vue'

export interface ChatMessage {
  role: 'ai' | 'user'
  text: string
}

export type WsStatus = 'disconnected' | 'connecting' | 'connected' | 'error'

export function useAiChatSocket() {
  const status = ref<WsStatus>('disconnected')
  const isThinking = ref(false)
  const messages = ref<ChatMessage[]>([
    { role: 'ai', text: 'Привет! Я твой ИИ-помощник на базе YandexGPT. Задай вопрос по заданию, и я помогу найти решение.' }
  ])

  let socket: WebSocket | null = null

  async function getTicket(token: string): Promise<string> {
    const res = await fetch('/api/v1/chat/tickets', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`
      }
    })
    if (!res.ok) {
      throw new Error(`Ticket failed with status ${res.status}`)
    }
    const data = await res.json()
    return data.ticket
  }

  async function connect() {
    if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) {
      return
    }

    const token = localStorage.getItem('niko_access_token')
    if (!token) {
      status.value = 'error'
      return
    }

    status.value = 'connecting'

    try {
      const ticket = await getTicket(token)
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const wsUrl = `${protocol}//${window.location.host}/api/v1/chat/stream`

      socket = new WebSocket(wsUrl, ['niko.chat.v1', `ticket.${ticket}`])

      socket.onopen = () => {
        status.value = 'connected'
      }

      socket.onmessage = (event: MessageEvent) => {
        isThinking.value = false
        try {
          const data = JSON.parse(event.data)
          if (data.type === 'hint' && data.text) {
            messages.value.push({ role: 'ai', text: data.text })
          } else if (data.type === 'error' && data.text) {
            messages.value.push({ role: 'ai', text: data.text })
          }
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
      }
    } catch {
      status.value = 'error'
    }
  }

  function sendMessage(text: string, questionId: string = 'b1_q1', hintLevel: number = 1) {
    const cleanText = text.trim()
    if (!cleanText) return

    messages.value.push({ role: 'user', text: cleanText })
    isThinking.value = true

    if (socket && socket.readyState === WebSocket.OPEN) {
      const payload = {
        type: 'user_message',
        requestId: 'req-' + Date.now(),
        sessionId: '00000000-0000-4000-8000-000000000001',
        questionId: (questionId && questionId.trim()) ? questionId : 'b1_q1',
        hintLevel: (typeof hintLevel === 'number' && hintLevel >= 1 && hintLevel <= 4) ? hintLevel : 1,
        text: cleanText
      }
      socket.send(JSON.stringify(payload))
    } else {
      isThinking.value = false
      messages.value.push({
        role: 'ai',
        text: 'Ошибка связи с сокетом чата. Проверьте авторизацию или обновите страницу.'
      })
    }
  }

  function disconnect() {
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
