import { afterEach, describe, expect, it } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import ConfirmDialog from '@/components/ConfirmDialog.vue'

let w: VueWrapper | null = null
afterEach(() => { w?.unmount(); w = null })
const make = (props: Record<string, unknown> = {}) =>
  (w = mount(ConfirmDialog, { attachTo: document.body, props: { title: 'Удалить?', message: 'Нельзя отменить', confirmLabel: 'Удалить', ...props } }))

describe('ConfirmDialog — двухшаговое подтверждение', () => {
  it('роль alertdialog, подписан и описан; фокус сначала на «Отмена»', async () => {
    make()
    await new Promise((r) => setTimeout(r))
    const dlg = w!.get('[role="alertdialog"]')
    expect(dlg.attributes('aria-modal')).toBe('true')
    expect(document.getElementById(dlg.attributes('aria-labelledby')!)!.textContent).toBe('Удалить?')
    expect(document.activeElement?.hasAttribute('data-cancel')).toBe(true)
  })

  it('подтверждение отправляет confirm, отмена — cancel', async () => {
    make()
    await w!.get('[data-confirm]').trigger('click')
    await w!.get('[data-cancel]').trigger('click')
    expect(w!.emitted('confirm')).toHaveLength(1)
    expect(w!.emitted('cancel')).toHaveLength(1)
  })

  it('Esc закрывает без подтверждения', async () => {
    make()
    await w!.get('[role="alertdialog"]').trigger('keydown', { key: 'Escape' })
    expect(w!.emitted('cancel')).toHaveLength(1)
    expect(w!.emitted('confirm')).toBeUndefined()
  })

  it('requireText: кнопка неактивна, пока не введено точное название', async () => {
    make({ requireText: '7А' })
    const btn = w!.get('[data-confirm]')
    expect((btn.element as HTMLButtonElement).disabled).toBe(true)
    await w!.get('input').setValue('7Б')
    expect((btn.element as HTMLButtonElement).disabled).toBe(true)
    await w!.get('input').setValue('7А')
    expect((btn.element as HTMLButtonElement).disabled).toBe(false)
    await btn.trigger('click')
    expect(w!.emitted('confirm')).toHaveLength(1)
  })

  it('busy блокирует повторное подтверждение', () => {
    make({ busy: true })
    expect((w!.get('[data-confirm]').element as HTMLButtonElement).disabled).toBe(true)
  })
})
