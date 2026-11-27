<script setup lang="ts">
import { ref, watchEffect } from 'vue'
import { BarController, BarElement, CategoryScale, Chart, LinearScale, Tooltip } from 'chart.js'

const props = defineProps<{
  title: string
  scores: { name: string; averageScore: number }[]
}>()
const canvas = ref<HTMLCanvasElement | null>(null)
const numberFormat = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2 })

Chart.register(BarController, BarElement, CategoryScale, LinearScale, Tooltip)

watchEffect((onCleanup) => {
  if (!canvas.value) return
  const chart = new Chart(canvas.value, {
    type: 'bar',
    data: {
      labels: props.scores.map((entry) => entry.name),
      datasets: [{
        label: 'Средний балл',
        data: props.scores.map((entry) => entry.averageScore),
        backgroundColor: '#767d5c',
        maxBarThickness: 68,
      }],
    },
    options: {
      animation: false,
      locale: 'ru-RU',
      maintainAspectRatio: false,
      scales: { y: { beginAtZero: true, title: { display: true, text: 'Баллы' } } },
    },
  })
  onCleanup(() => chart.destroy())
}, { flush: 'post' })
</script>

<template>
  <figure class="score-chart">
    <figcaption>{{ title }}</figcaption>
    <div class="chart-canvas">
      <canvas ref="canvas" role="img" :aria-label="title"></canvas>
    </div>
    <details>
      <summary>Данные графика</summary>
      <table :aria-label="title">
        <thead><tr><th scope="col">Показатель</th><th scope="col">Средний балл</th></tr></thead>
        <tbody>
          <tr v-for="entry in scores" :key="entry.name">
            <th scope="row">{{ entry.name }}</th>
            <td>{{ numberFormat.format(entry.averageScore) }}</td>
          </tr>
        </tbody>
      </table>
    </details>
  </figure>
</template>

<style scoped>
.score-chart { margin: 0; min-width: 0; }
figcaption { margin-bottom: 0.75rem; font-weight: 600; }
.chart-canvas { position: relative; height: 240px; }
details { margin-top: 0.75rem; }
summary { cursor: pointer; }
table { margin-top: 0.75rem; border-collapse: collapse; text-align: left; }
th, td { padding: 0.3rem 0.8rem 0.3rem 0; }
</style>
