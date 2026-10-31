import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import PaginationBar from '@/components/PaginationBar.vue'

describe('PaginationBar (limit/offset)', () => {
  it('показывает диапазон и страницы, шлёт новый offset', async () => {
    const w = mount(PaginationBar, { props: { total: 47, limit: 10, offset: 10 } })
    expect(w.text()).toContain('11–20 из 47')
    expect(w.text()).toContain('Стр. 2 из 5')
    const [prev, next] = w.findAll('button')
    await next!.trigger('click')
    await prev!.trigger('click')
    expect(w.emitted('update:offset')).toEqual([[20], [0]])
  })
  it('на краях кнопки отключены; пустой список даёт 0–0', () => {
    const first = mount(PaginationBar, { props: { total: 47, limit: 10, offset: 0 } })
    expect((first.findAll('button')[0]!.element as HTMLButtonElement).disabled).toBe(true)
    const last = mount(PaginationBar, { props: { total: 47, limit: 10, offset: 40 } })
    expect((last.findAll('button')[1]!.element as HTMLButtonElement).disabled).toBe(true)
    expect(last.text()).toContain('41–47 из 47')
    expect(mount(PaginationBar, { props: { total: 0, limit: 10, offset: 0 } }).text()).toContain('0–0 из 0')
  })
})
