import { useToast } from '../components/toast'

export function useCopy() {
  const { notify } = useToast()

  const copy = async (text: string, label = '短链') => {
    try {
      await navigator.clipboard.writeText(text)
      notify(`已复制${label}.`, 'success')
    } catch {
      const textarea = document.createElement('textarea')
      textarea.value = text
      textarea.style.position = 'fixed'
      textarea.style.opacity = '0'
      document.body.appendChild(textarea)
      textarea.select()
      const ok = document.execCommand('copy')
      document.body.removeChild(textarea)
      if (ok) {
        notify(`已复制${label}.`, 'success')
      } else {
        notify('复制失败, 请手动选择.', 'error')
      }
    }
  }

  return { copy }
}
