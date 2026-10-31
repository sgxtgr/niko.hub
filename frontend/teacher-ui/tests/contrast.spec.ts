import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import { contrastRatio } from '@/utils/contrast'

/** NFR-17 / T-14: обычный текст ≥ 4.5:1 (WCAG 2.1 AA) в светлой и тёмной теме. */
const css = readFileSync(resolve(process.cwd(), 'src/styles/tokens.css'), 'utf8')
const [lightPart, darkPart = ''] = css.split('@media (prefers-color-scheme: dark)')

function tokens(block: string): Record<string, string> {
  const out: Record<string, string> = {}
  for (const m of block.matchAll(/--([a-z0-9-]+):\s*(#[0-9a-fA-F]{3,6})\s*;/g)) out[m[1]!] = m[2]!
  return out
}
const light = tokens(lightPart)
const dark = { ...light, ...tokens(darkPart) }

const TEXT_PAIRS: [string, string][] = [
  ['text', 'bg'], ['text', 'surface'], ['text', 'surface-2'],
  ['text-2', 'bg'], ['text-2', 'surface'], ['text-2', 'surface-2'],
  ['muted', 'bg'], ['muted', 'surface'], ['muted', 'surface-2'],
  ['accent', 'surface'], ['accent', 'bg'], ['accent', 'accent-soft'],
  ['on-accent', 'accent'], ['on-accent', 'accent-hover'],
  ['danger', 'surface'], ['danger', 'danger-soft'], ['on-danger', 'danger'], ['on-danger', 'danger-hover'],
  ['success', 'surface'], ['success', 'success-soft'],
  ['warn', 'surface'], ['warn', 'warn-soft'],
  ['seq-1-ink', 'seq-1'], ['seq-2-ink', 'seq-2'], ['seq-3-ink', 'seq-3'], ['seq-4-ink', 'seq-4'], ['seq-5-ink', 'seq-5'],
]

describe.each([['светлая', light], ['тёмная', dark]] as const)('контраст текста — %s тема', (_name, t) => {
  it.each(TEXT_PAIRS)('%s на %s ≥ 4.5:1', (fg, bg) => {
    expect(t[fg], `нет токена --${fg}`).toBeDefined()
    expect(t[bg], `нет токена --${bg}`).toBeDefined()
    expect(contrastRatio(t[fg]!, t[bg]!)).toBeGreaterThanOrEqual(4.5)
  })

  it('границы полей ввода ≥ 3:1 к поверхности (WCAG 1.4.11)', () => {
    expect(contrastRatio(t.border!, t.surface!)).toBeGreaterThanOrEqual(3)
    expect(contrastRatio(t.border!, t.bg!)).toBeGreaterThanOrEqual(3)
  })
})

it('функция контраста корректна на эталонах', () => {
  expect(contrastRatio('#000000', '#ffffff')).toBeCloseTo(21, 0)
  expect(contrastRatio('#777777', '#ffffff')).toBeCloseTo(4.48, 1)
})
