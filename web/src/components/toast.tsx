import { createContext, useCallback, useContext, useMemo, useRef } from 'react'
import type { CSSProperties, ReactNode } from 'react'
import { Toaster, toast } from 'sonner'
import { IcAlert, IcCheck, IcTriangle } from './icons'

export type ToastTone = 'success' | 'warning' | 'error'

interface ToastContextValue {
  notify: (message: string, tone?: ToastTone) => void
}

const DURATIONS: Record<ToastTone, number> = {
  success: 3000,
  warning: 5000,
  error: 5000,
}

const COLORS: Record<ToastTone, string> = {
  success: 'var(--success)',
  warning: 'var(--warning)',
  error: 'var(--danger)',
}

const ICONS: Record<ToastTone, ReactNode> = {
  success: <IcCheck className="h-4 w-4" style={{ color: 'var(--success)' }} />,
  warning: <IcTriangle className="h-4 w-4" style={{ color: 'var(--warning)' }} />,
  error: <IcAlert className="h-4 w-4" style={{ color: 'var(--danger)' }} />,
}

const MAX_TOASTS = 5
const TOASTER_STYLE = { '--width': '320px' } as CSSProperties

const ToastContext = createContext<ToastContextValue | null>(null)

export function ToastProvider({ children }: { children: ReactNode }) {
  const queue = useRef<Array<string | number>>([])

  const notify = useCallback((message: string, tone: ToastTone = 'success') => {
    const text = message.trim()
    if (!text) {
      return
    }
    while (queue.current.length >= MAX_TOASTS) {
      const oldest = queue.current.shift()
      if (oldest !== undefined) {
        toast.dismiss(oldest)
      }
    }
    const color = COLORS[tone]
    const id = toast[tone](text, {
      duration: DURATIONS[tone],
      icon: ICONS[tone],
      dismissible: false,
      closeButton: false,
      style: {
        padding: '10px 14px',
        borderRadius: '8px',
        background: `color-mix(in srgb, ${color} 10%, var(--surface))`,
        borderColor: `color-mix(in srgb, ${color} 30%, var(--line))`,
        color,
        fontSize: '14px',
      },
      onAutoClose: () => {
        queue.current = queue.current.filter((item) => item !== id)
      },
    })
    queue.current.push(id)
  }, [])

  const value = useMemo(() => ({ notify }), [notify])

  return (
    <ToastContext.Provider value={value}>
      {children}
      <Toaster
        position="top-center"
        theme="system"
        duration={DURATIONS.success}
        gap={8}
        offset={72}
        visibleToasts={MAX_TOASTS}
        closeButton={false}
        containerAriaLabel="通知"
        style={TOASTER_STYLE}
      />
    </ToastContext.Provider>
  )
}

export function useToast(): ToastContextValue {
  const value = useContext(ToastContext)
  if (value === null) {
    throw new Error('useToast must be used inside ToastProvider')
  }
  return value
}
