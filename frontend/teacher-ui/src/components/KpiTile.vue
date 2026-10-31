<script setup lang="ts">
defineProps<{ label: string; value: string; hint?: string }>()
</script>

<template>
  <div class="kpi card">
    <p class="kpi__label">{{ label }}</p>
    <p class="kpi__value">{{ value }}</p>
    <p v-if="hint" class="kpi__hint">{{ hint }}</p>
  </div>
</template>

<style scoped>
.kpi { display: flex; flex-direction: column; gap: 2px; padding: 12px 16px; min-width: 0; }
.kpi__label { color: var(--text-2); font-size: 0.875rem; font-weight: 600; }
.kpi__value { font-size: 1.875rem; font-weight: 700; line-height: 1.2; font-variant-numeric: tabular-nums; }
.kpi__hint { color: var(--muted); font-size: 0.8125rem; }
</style>
