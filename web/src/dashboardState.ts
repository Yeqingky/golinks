import type { Link } from './types'

export type DialogState =
  | { kind: 'create' }
  | { kind: 'edit'; link: Link }
  | { kind: 'stats'; link: Link }
  | { kind: 'delete'; link: Link }
  | null
