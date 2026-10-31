<script setup lang="ts">
import { computed } from 'vue'

/** Offset-пагинация (limit/offset, ТЗ 7.2). */
const props = defineProps<{ total: number; limit: number; offset: number; label?: string }>()
const emit = defineEmits<{ 'update:offset': [value: number] }>()

const from = computed(() => (props.total === 0 ? 0 : props.offset + 1))
const to = computed(() => Math.min(props.offset + props.limit, props.total))
const page = computed(() => Math.floor(props.offset / props.limit) + 1)
const pages = computed(() => Math.max(Math.ceil(props.total / props.limit), 1))
</script>

<template>
  <nav class="pager" :aria-label="label ?? 'Постраничная навигация'">
    <p class="pager__info" aria-live="polite">{{ from }}–{{ to }} из {{ total }}</p>
    <div class="pager__ctrl">
      <button type="button" class="btn btn--ghost btn--sm" :disabled="offset <= 0" @click="emit('update:offset', Math.max(offset - limit, 0))">← Назад</button>
      <span class="pager__page">Стр. {{ page }} из {{ pages }}</span>
      <button type="button" class="btn btn--ghost btn--sm" :disabled="offset + limit >= total" @click="emit('update:offset', offset + limit)">Вперёд →</button>
    </div>
  </nav>
</template>

<style scoped>
.pager { display: flex; justify-content: space-between; align-items: center; gap: 12px; flex-wrap: wrap; padding: 8px 4px 0; }
.pager__info, .pager__page { color: var(--text-2); font-size: 0.9375rem; font-variant-numeric: tabular-nums; }
.pager__ctrl { display: flex; align-items: center; gap: 10px; }
</style>
