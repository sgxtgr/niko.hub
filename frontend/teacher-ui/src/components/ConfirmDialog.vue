<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'

/**
 * Двухшаговое подтверждение деструктивных действий (ТЗ 4.2.2).
 * Шаг 1 — пользователь нажимает кнопку действия, открывается этот диалог.
 * Шаг 2 — подтверждение в диалоге; для необратимых объектов (класс) нужно ещё вписать название.
 */
const props = withDefaults(defineProps<{
  title: string
  message: string
  confirmLabel: string
  cancelLabel?: string
  danger?: boolean
  /** Если задано — кнопка подтверждения активна только после точного ввода этого текста */
  requireText?: string
  busy?: boolean
}>(), { cancelLabel: 'Отмена', danger: true, requireText: undefined, busy: false })

const emit = defineEmits<{ confirm: []; cancel: [] }>()

const typed = ref('')
const root = ref<HTMLElement | null>(null)
const opener = typeof document !== 'undefined' ? (document.activeElement as HTMLElement | null) : null
const uid = `dlg-${Math.random().toString(36).slice(2, 8)}`

const canConfirm = computed(() => !props.busy && (props.requireText === undefined || typed.value.trim() === props.requireText.trim()))

function focusables(): HTMLElement[] {
  return Array.from(root.value?.querySelectorAll<HTMLElement>('button:not([disabled]), input:not([disabled])') ?? [])
}

function onKeydown(e: KeyboardEvent): void {
  if (e.key === 'Escape') { e.stopPropagation(); emit('cancel'); return }
  if (e.key !== 'Tab') return
  const items = focusables()
  if (!items.length) return
  const first = items[0]!
  const last = items[items.length - 1]!
  if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus() }
  else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus() }
}

onMounted(async () => {
  await nextTick()
  // Безопасный фокус: на «Отмена» (или поле ввода), а не на разрушающую кнопку
  const target = root.value?.querySelector<HTMLElement>(props.requireText !== undefined ? 'input' : '[data-cancel]')
  target?.focus()
})
onBeforeUnmount(() => opener?.focus?.())
</script>

<template>
  <div class="overlay" @mousedown.self="emit('cancel')">
    <div
      ref="root"
      class="dialog"
      role="alertdialog"
      aria-modal="true"
      :aria-labelledby="`${uid}-t`"
      :aria-describedby="`${uid}-d`"
      @keydown="onKeydown"
    >
      <h2 :id="`${uid}-t`">{{ title }}</h2>
      <p :id="`${uid}-d`" class="dialog__msg">{{ message }}</p>
      <div v-if="requireText !== undefined" class="field">
        <label :for="`${uid}-i`">Для подтверждения введите: <span class="mono dialog__phrase">{{ requireText }}</span></label>
        <input :id="`${uid}-i`" v-model="typed" class="input" type="text" autocomplete="off" @keydown.enter.prevent="canConfirm && emit('confirm')" />
      </div>
      <div class="dialog__actions">
        <button type="button" class="btn btn--ghost" data-cancel @click="emit('cancel')">{{ cancelLabel }}</button>
        <button type="button" class="btn" :class="danger ? 'btn--danger' : ''" data-confirm :disabled="!canConfirm" @click="emit('confirm')">
          {{ busy ? 'Выполняется…' : confirmLabel }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.overlay { position: fixed; inset: 0; z-index: 50; display: grid; place-items: center; background: rgb(10 12 16 / 0.62); padding: 16px; }
.dialog { width: min(480px, 100%); background: var(--surface); color: var(--text); border: 2px solid var(--border); border-radius: 12px; padding: 20px; display: flex; flex-direction: column; gap: 14px; box-shadow: 0 12px 40px rgb(0 0 0 / 0.35); }
.dialog__msg { color: var(--text-2); }
.dialog__phrase { background: var(--surface-2); padding: 1px 6px; border-radius: 4px; color: var(--text); }
.dialog__actions { display: flex; justify-content: flex-end; gap: 10px; }
</style>
