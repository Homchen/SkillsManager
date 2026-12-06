import {describe, expect, it, vi} from 'vitest'
import {
  APP_TOAST_DURATION_MS,
  APP_TOAST_ERROR_DURATION_MS,
  APP_TOAST_WARN_DURATION_MS,
  appendToast,
  dismissToastItem,
  notifyPageError,
  toastDurationMs,
  type ToastItem,
} from './appToast'

function item(id: string): ToastItem {
  return {id, message: id, tone: 'info'}
}

describe('toastDurationMs', () => {
  it('keeps short success and info toasts at the default duration', () => {
    expect(toastDurationMs('success', '已保存')).toBe(APP_TOAST_DURATION_MS)
    expect(toastDurationMs('info', '已跳过')).toBe(APP_TOAST_DURATION_MS)
  })

  it('gives errors a longer base duration than success', () => {
    expect(toastDurationMs('error', '保存失败')).toBe(APP_TOAST_ERROR_DURATION_MS)
    expect(toastDurationMs('warn', '提权未完成')).toBe(APP_TOAST_WARN_DURATION_MS)
  })

  it('adds reading time for long export paths and save-failure reasons', () => {
    const long =
      '已导出 3 个 skill → C:\\Users\\Administrator\\Downloads\\skills-export-very-long-name.zip；无法打开所在位置'
    expect(toastDurationMs('error', long)).toBeGreaterThan(APP_TOAST_ERROR_DURATION_MS)
    expect(toastDurationMs('success', long)).toBeGreaterThan(APP_TOAST_DURATION_MS)
    expect(toastDurationMs('error', long)).toBeGreaterThan(toastDurationMs('success', long))
  })
})

describe('appendToast', () => {
  it('keeps multiple toasts visible at once', () => {
    const next = appendToast([item('a')], item('b'))
    expect(next.map((t) => t.id)).toEqual(['a', 'b'])
  })

  it('drops the oldest toast when over the cap', () => {
    const stacked = appendToast(
      [item('a'), item('b'), item('c')],
      item('d'),
      3,
    )
    expect(stacked.map((t) => t.id)).toEqual(['b', 'c', 'd'])
  })
})

describe('dismissToastItem', () => {
  it('removes one toast by id and clears all when id is omitted', () => {
    const current = [item('a'), item('b')]
    expect(dismissToastItem(current, 'a').map((t) => t.id)).toEqual(['b'])
    expect(dismissToastItem(current)).toEqual([])
  })
})

describe('notifyPageError', () => {
  it('keeps elevation prompts inline and toasts other errors', () => {
    const showToast = vi.fn()
    const setInlineError = vi.fn()

    notifyPageError('源仓路径不存在', showToast, setInlineError)
    expect(showToast).toHaveBeenCalledWith({message: '源仓路径不存在', tone: 'error'})
    expect(setInlineError).not.toHaveBeenCalled()

    showToast.mockClear()
    notifyPageError('需要管理员权限才能创建符号链接', showToast, setInlineError)
    expect(setInlineError).toHaveBeenCalledWith('需要管理员权限才能创建符号链接')
    expect(showToast).not.toHaveBeenCalled()
  })
})
