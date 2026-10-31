<script setup lang="ts">
import { ref } from 'vue'

/** Рамка графика: заголовок, пояснение и обязательная табличная альтернатива (WCAG: график не только цветом). */
defineProps<{ title: string; description?: string }>()
const asTable = ref(false)
</script>

<template>
  <section class="card frame" :aria-label="title">
    <header class="frame__head">
      <div>
        <h2>{{ title }}</h2>
        <p v-if="description" class="hint">{{ description }}</p>
      </div>
      <button type="button" class="btn btn--ghost btn--sm" :aria-pressed="asTable" @click="asTable = !asTable">
        {{ asTable ? 'Показать график' : 'Показать таблицей' }}
      </button>
    </header>
    <div v-if="!asTable"><slot /></div>
    <div v-else class="table-wrap"><slot name="table" /></div>
  </section>
</template>

<style scoped>
.frame { display: flex; flex-direction: column; gap: 10px; min-width: 0; }
.frame__head { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; }
</style>
