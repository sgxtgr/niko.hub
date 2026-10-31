<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts/core'
import { BarChart, LineChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import type { EChartsCoreOption } from 'echarts/core'
import { readColors, type ChartColors } from './chartColors'

echarts.use([BarChart, LineChart, GridComponent, LegendComponent, TooltipComponent, CanvasRenderer])

const props = defineProps<{ build: (c: ChartColors) => EChartsCoreOption; label: string; height?: number }>()

const host = ref<HTMLDivElement | null>(null)
let chart: echarts.ECharts | null = null
let ro: ResizeObserver | null = null
let mq: MediaQueryList | null = null

function render(): void {
  if (!host.value) return
  chart ??= echarts.init(host.value, undefined, { renderer: 'canvas' })
  chart.setOption(props.build(readColors(host.value)), true)
}

onMounted(() => {
  render()
  ro = new ResizeObserver(() => chart?.resize())
  ro.observe(host.value!)
  mq = window.matchMedia?.('(prefers-color-scheme: dark)') ?? null
  mq?.addEventListener('change', render)
})
onBeforeUnmount(() => {
  ro?.disconnect()
  mq?.removeEventListener('change', render)
  chart?.dispose()
  chart = null
})
watch(() => props.build, render)
</script>

<template>
  <div ref="host" class="echart" role="img" :aria-label="label" :style="{ height: `${height ?? 260}px` }" />
</template>

<style scoped>
.echart { width: 100%; min-width: 0; }
</style>
