import {isAdminElevationPrompt} from './elevationPrompt'

export type ToastTone = 'info' | 'success' | 'warn' | 'error'

export type ToastInput = {
  message: string
  tone: ToastTone
}

export type ToastItem = ToastInput & {
  id: string
}

export const APP_TOAST_DURATION_MS = 1500
export const APP_TOAST_WARN_DURATION_MS = 3500
export const APP_TOAST_ERROR_DURATION_MS = 6000
export const APP_TOAST_MAX_VISIBLE = 5

const BASE_DURATION_MS: Record<ToastTone, number> = {
  info: APP_TOAST_DURATION_MS,
  success: APP_TOAST_DURATION_MS,
  warn: APP_TOAST_WARN_DURATION_MS,
  error: APP_TOAST_ERROR_DURATION_MS,
}

/** Extra reading time for long copy such as export paths or save-failure reasons. */
export function toastDurationMs(tone: ToastTone, message = ''): number {
  const extra = Math.min(4000, Math.max(0, message.length - 24) * 40)
  return BASE_DURATION_MS[tone] + extra
}

export function appendToast(
  current: ToastItem[],
  next: ToastItem,
  maxVisible = APP_TOAST_MAX_VISIBLE,
): ToastItem[] {
  const stacked = [...current, next]
  if (stacked.length <= maxVisible) return stacked
  return stacked.slice(stacked.length - maxVisible)
}

export function dismissToastItem(current: ToastItem[], id?: string): ToastItem[] {
  if (!id) return []
  return current.filter((item) => item.id !== id)
}

/** Keep administrator-elevation errors as inline banners; everything else becomes a toast. */
export function notifyPageError(
  message: string,
  showToast: (toast: ToastInput) => void,
  setInlineError: (message: string) => void,
): void {
  const text = message.trim()
  if (!text) return
  if (isAdminElevationPrompt(text)) {
    setInlineError(text)
    return
  }
  showToast({message: text, tone: 'error'})
}
