export interface ChartColors {
  text: string; text2: string; muted: string; grid: string; surface: string
  series: string[]; seq: string[]
}

/** Цвета читаются из CSS-токенов, поэтому график следует светлой/тёмной теме без дублирования палитры. */
export function readColors(el: Element): ChartColors {
  const s = getComputedStyle(el)
  const v = (n: string) => s.getPropertyValue(n).trim()
  return {
    text: v('--text'), text2: v('--text-2'), muted: v('--muted'), grid: v('--border-soft'), surface: v('--surface'),
    series: [v('--series-1'), v('--series-2'), v('--series-3')],
    seq: [v('--seq-1'), v('--seq-2'), v('--seq-3'), v('--seq-4'), v('--seq-5')],
  }
}
