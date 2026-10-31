<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import EChart from '@/components/EChart.vue'
import type { ChartColors } from '@/components/chartColors'
import ChartFrame from '@/components/ChartFrame.vue'
import KpiTile from '@/components/KpiTile.vue'
import PaginationBar from '@/components/PaginationBar.vue'
import { useClassesStore } from '@/stores/classes'
import { useStatsStore } from '@/stores/stats'
import { EVENT_LABEL, LITERACY_LABEL, formatDateTime, formatPercent, formatScore, formatShortDate } from '@/utils/format'
import type { LiteracyKind, ProctoringEventType } from '@/api/types'

/**
 * Дашборд класса (FR-12) + журнал событий прокторинга (FR-05, AC-03).
 * Верстка рассчитана на 1280×720 без горизонтальной прокрутки (NFR-14, AC-09).
 */
const route = useRoute()
const router = useRouter()
const classes = useClassesStore()
const store = useStatsStore()
const classId = computed(() => String(route.params.id))
const cls = computed(() => classes.items.find((c) => c.id === classId.value))
const LITERACIES: LiteracyKind[] = ['math', 'science', 'finance']
const EVENT_TYPES = Object.keys(EVENT_LABEL) as ProctoringEventType[]
const EVENT_ICON: Record<ProctoringEventType, string> = { tab_switch: '⇄', focus_lost: '◌', copy: '⧉', paste: '⎘', fullscreen_exit: '⤢' }

onMounted(async () => { if (!classes.items.length) await classes.load(); await store.load(classId.value) })
watch(classId, (id) => store.load(id))

const weakest = computed(() => [...(store.stats?.weakTopics ?? [])].sort((a, b) => b.errorRate - a.errorRate)[0])

function dynamicsOption(c: ChartColors) {
  const d = store.stats?.dynamics ?? []
  return {
    animation: false,
    grid: { left: 44, right: 16, top: 16, bottom: 28 },
    tooltip: { trigger: 'axis', backgroundColor: c.surface, borderColor: c.grid, textStyle: { color: c.text } },
    xAxis: { type: 'category', data: d.map((x) => formatShortDate(x.date)), axisLine: { lineStyle: { color: c.grid } }, axisLabel: { color: c.text2 }, axisTick: { show: false } },
    yAxis: { type: 'value', min: 0, max: store.stats?.maxScore ?? 35, interval: 5, splitLine: { lineStyle: { color: c.grid } }, axisLabel: { color: c.text2 } },
    series: [{ name: 'Средний балл', type: 'line', data: d.map((x) => x.averageScore), lineStyle: { width: 2, color: c.series[0] }, itemStyle: { color: c.series[0], borderColor: c.surface, borderWidth: 2 }, symbolSize: 9 }],
  }
}

function levelsOption(c: ChartColors) {
  const rows = store.stats?.levelDistribution ?? []
  const mk = (name: string, key: 'belowBasic' | 'basic' | 'aboveBasic', color: string) => ({
    name, type: 'bar' as const, stack: 'lvl', barMaxWidth: 64, data: rows.map((r) => r[key]),
    itemStyle: { color, borderColor: c.surface, borderWidth: 2 },
    label: { show: true, color: '#ffffff', formatter: (p: { value: number }) => (p.value ? String(p.value) : '') },
  })
  return {
    animation: false,
    grid: { left: 44, right: 16, top: 38, bottom: 28 },
    legend: { top: 0, textStyle: { color: c.text2 }, icon: 'roundRect' },
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' }, backgroundColor: c.surface, borderColor: c.grid, textStyle: { color: c.text } },
    xAxis: { type: 'category', data: rows.map((r) => LITERACY_LABEL[r.literacy]), axisLabel: { color: c.text2, interval: 0, width: 120, overflow: 'break' as const }, axisLine: { lineStyle: { color: c.grid } }, axisTick: { show: false } },
    yAxis: { type: 'value', name: 'учеников', nameTextStyle: { color: c.muted }, splitLine: { lineStyle: { color: c.grid } }, axisLabel: { color: c.text2 } },
    series: [mk('Ниже базового', 'belowBasic', c.seq[1] ?? ''), mk('Базовый', 'basic', c.seq[2] ?? ''), mk('Выше базового', 'aboveBasic', c.seq[3] ?? '')],
  }
}

/** Шаг ступени тепловой карты по доле ошибок. */
const step = (rate: number): 1 | 2 | 3 | 4 | 5 => (rate < 0.2 ? 1 : rate < 0.35 ? 2 : rate < 0.5 ? 3 : rate < 0.65 ? 4 : 5)
const topicsBy = (l: LiteracyKind) => (store.stats?.weakTopics ?? []).filter((t) => t.literacy === l)

const eventsFrom = computed(() => store.events?.offset ?? 0)
async function changeEventPage(o: number): Promise<void> { store.eventOffset = o; await store.loadEvents(classId.value) }
async function changeEventType(): Promise<void> { store.eventOffset = 0; await store.loadEvents(classId.value) }
const goClass = (e: Event) => router.push(`/teacher/classes/${(e.target as HTMLSelectElement).value}/stats`)
</script>

<template>
  <div class="page">
    <div class="page__head">
      <div>
        <RouterLink :to="`/teacher/classes/${classId}`">← Состав класса</RouterLink>
        <h1>Статистика: {{ cls?.name ?? 'класс' }}</h1>
      </div>
      <div class="field">
        <label for="cls">Класс</label>
        <select id="cls" class="input" :value="classId" @change="goClass"><option v-for="c in classes.items" :key="c.id" :value="c.id">{{ c.name }}</option></select>
      </div>
    </div>

    <div v-if="store.error" class="alert alert--bad" role="alert">{{ store.error }}</div>
    <p v-if="store.loading" class="hint" role="status">Загружаем статистику…</p>

    <template v-if="store.stats">
      <div class="kpis">
        <KpiTile label="Средний балл" :value="formatScore(store.stats.averageScore)" :hint="store.stats.averageScore === null ? 'нет проверенных работ' : `из ${store.stats.maxScore}`" />
        <KpiTile label="Учеников в классе" :value="String(store.stats.studentsCount)" />
        <KpiTile label="Нарушений прокторинга" :value="String(store.stats.incidentsCount)" hint="за всё время" />
        <KpiTile label="Слабейшая тема" :value="weakest ? formatPercent(weakest.errorRate) : '—'" :hint="weakest ? `ошибок · ${weakest.topic}` : ''" />
      </div>

      <div class="charts">
        <ChartFrame title="Динамика среднего балла" description="По неделям, максимум — 35 баллов">
          <EChart :build="dynamicsOption" label="Линейный график: средний балл класса по неделям" />
          <template #table>
            <table class="table table--dense"><caption class="sr-only">Средний балл по неделям</caption>
              <thead><tr><th scope="col">Неделя</th><th scope="col" class="num">Средний балл</th></tr></thead>
              <tbody><tr v-for="d in store.stats.dynamics" :key="d.date"><th scope="row">{{ formatShortDate(d.date) }}</th><td class="num">{{ formatScore(d.averageScore) }}</td></tr></tbody>
            </table>
          </template>
        </ChartFrame>

        <ChartFrame title="Уровни функциональной грамотности" description="Число учеников по уровням для каждого направления">
          <EChart :build="levelsOption" label="Столбчатая диаграмма: ученики по уровням грамотности" />
          <template #table>
            <table class="table table--dense"><caption class="sr-only">Ученики по уровням грамотности</caption>
              <thead><tr><th scope="col">Направление</th><th scope="col" class="num">Ниже базового</th><th scope="col" class="num">Базовый</th><th scope="col" class="num">Выше базового</th></tr></thead>
              <tbody><tr v-for="r in store.stats.levelDistribution" :key="r.literacy"><th scope="row">{{ LITERACY_LABEL[r.literacy] }}</th><td class="num">{{ r.belowBasic }}</td><td class="num">{{ r.basic }}</td><td class="num">{{ r.aboveBasic }}</td></tr></tbody>
            </table>
          </template>
        </ChartFrame>
      </div>

      <section class="card" aria-labelledby="weak-h">
        <h2 id="weak-h">Карта западающих тем</h2>
        <p class="hint">Доля ошибочных ответов по темам; чем темнее ячейка, тем больше ошибок.</p>
        <div class="heat">
          <div v-for="l in LITERACIES" :key="l" class="heat__col">
            <h3>{{ LITERACY_LABEL[l] }}</h3>
            <ul class="heat__list">
              <li v-for="t in topicsBy(l)" :key="t.topic" class="cell" :style="{ background: `var(--seq-${step(t.errorRate)})`, color: `var(--seq-${step(t.errorRate)}-ink)` }" :title="`${t.topic}: ${formatPercent(t.errorRate)} ошибок`">
                <span>{{ t.topic }}</span><strong>{{ formatPercent(t.errorRate) }}</strong>
              </li>
            </ul>
          </div>
        </div>
      </section>

      <section class="card" aria-labelledby="proc-h">
        <div class="page__head">
          <div><h2 id="proc-h">Журнал прокторинга</h2><p class="hint">Смена вкладки, потеря фокуса и блокируемые действия (AC-03)</p></div>
          <div class="field">
            <label for="etype">Тип события</label>
            <select id="etype" v-model="store.eventType" class="input" @change="changeEventType">
              <option value="">Все события</option>
              <option v-for="t in EVENT_TYPES" :key="t" :value="t">{{ EVENT_LABEL[t] }}</option>
            </select>
          </div>
        </div>
        <div class="table-wrap">
          <table class="table table--dense">
            <caption class="sr-only">События прокторинга класса</caption>
            <thead><tr><th scope="col">Время</th><th scope="col">Ученик</th><th scope="col">Событие</th><th scope="col" class="num">Задание</th></tr></thead>
            <tbody>
              <tr v-if="store.events && !store.events.items.length"><td colspan="4" class="hint">Событий нет — ученики в этом классе не нарушали правил.</td></tr>
              <tr v-for="e in store.events?.items ?? []" :key="e.id">
                <td>{{ formatDateTime(e.occurredAt) }}</td><td>{{ e.studentName }}</td>
                <td><span class="badge badge--warn"><span aria-hidden="true">{{ EVENT_ICON[e.eventType] }}</span> {{ EVENT_LABEL[e.eventType] }}</span></td>
                <td class="num">{{ e.taskNumber ?? '—' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <PaginationBar v-if="store.events" :total="store.events.total" :limit="store.events.limit" :offset="eventsFrom" label="Страницы журнала прокторинга" @update:offset="changeEventPage" />
      </section>
    </template>
  </div>
</template>

<style scoped>
.kpis { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.charts { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.heat { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; margin-top: 10px; }
.heat__col h3 { font-size: 0.9375rem; margin-bottom: 6px; }
.heat__list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 6px; }
.cell { display: flex; justify-content: space-between; gap: 10px; padding: 8px 12px; border-radius: 6px; border: 1px solid var(--border-soft); }
</style>
