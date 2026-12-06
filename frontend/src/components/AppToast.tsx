import {useCallback, useEffect, useRef, useState} from 'react'
import {
  APP_TOAST_DURATION_MS,
  appendToast,
  dismissToastItem,
  toastDurationMs,
  type ToastInput,
  type ToastItem,
  type ToastTone,
} from '../lib/appToast'

export type {ToastInput, ToastItem, ToastTone}
export {APP_TOAST_DURATION_MS, toastDurationMs}

type AppToastProps = {
  toasts: ToastItem[]
  onDismiss: (id: string) => void
}

type ToastItemViewProps = {
  toast: ToastItem
  onDismiss: (id: string) => void
}

function ToastItemView({toast, onDismiss}: ToastItemViewProps) {
  const timerRef = useRef<number | null>(null)
  const durationMs = toastDurationMs(toast.tone, toast.message)

  const clearTimer = useCallback(() => {
    if (timerRef.current == null) return
    window.clearTimeout(timerRef.current)
    timerRef.current = null
  }, [])

  const startTimer = useCallback(() => {
    clearTimer()
    timerRef.current = window.setTimeout(() => {
      timerRef.current = null
      onDismiss(toast.id)
    }, durationMs)
  }, [clearTimer, durationMs, onDismiss, toast.id])

  useEffect(() => {
    startTimer()
    return clearTimer
  }, [startTimer, clearTimer])

  return (
    <div
      className={`app-toast app-toast-${toast.tone}`}
      role={toast.tone === 'error' ? 'alert' : 'status'}
      aria-live={toast.tone === 'error' ? 'assertive' : 'polite'}
      onMouseEnter={clearTimer}
      onMouseLeave={startTimer}
    >
      {toast.message}
    </div>
  )
}

export function AppToast({toasts, onDismiss}: AppToastProps) {
  if (toasts.length === 0) return null

  return (
    <div className="app-toast-stack">
      {toasts.map((toast) => (
        <ToastItemView key={toast.id} toast={toast} onDismiss={onDismiss} />
      ))}
    </div>
  )
}

export function useAppToast() {
  const [toasts, setToasts] = useState<ToastItem[]>([])
  const seqRef = useRef(0)

  const dismissToast = useCallback((id?: string) => {
    setToasts((prev) => dismissToastItem(prev, id))
  }, [])

  const showToast = useCallback((next: ToastInput) => {
    seqRef.current += 1
    const item: ToastItem = {
      id: `toast-${seqRef.current}`,
      message: next.message,
      tone: next.tone,
    }
    setToasts((prev) => appendToast(prev, item))
  }, [])

  return {toasts, showToast, dismissToast}
}
