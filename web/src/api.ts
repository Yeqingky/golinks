import type {
  Account,
  AppSettings,
  CreateLinkInput,
  Domain,
  DomainInput,
  IPSource,
  Link,
  LinkList,
  RefList,
  SetupStatus,
  UpdateLinkInput,
} from './types'

export class ApiError extends Error {
  readonly status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export class UnauthorizedError extends ApiError {
  constructor(message: string) {
    super(message, 401)
    this.name = 'UnauthorizedError'
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers)
  if (init?.body !== undefined && !(init.body instanceof FormData)) {
    headers.set('Content-Type', 'application/json')
  }

  const timeout = AbortSignal.timeout(10_000)
  const signal = init?.signal ? AbortSignal.any([init.signal, timeout]) : timeout
  try {
    const response = await fetch(path, {
      ...init,
      headers,
      credentials: 'same-origin',
      signal,
    })

    if (response.status === 204) {
      return undefined as T
    }

    const data = await response.json().catch((error: unknown) => {
      if (signal.aborted) {
        throw error
      }
      return null
    })
    if (response.status === 401) {
      throw new UnauthorizedError(data?.error ?? '登录状态已失效')
    }
    if (!response.ok) {
      throw new ApiError(data?.error ?? `请求失败 (${response.status})`, response.status)
    }
    if (data === null) {
      throw new ApiError('服务器返回了无效响应', response.status)
    }
    return data as T
  } catch (error) {
    if (error instanceof ApiError) {
      throw error
    }
    throw new ApiError(timeout.aborted ? '请求超时, 请重试' : '无法连接服务器', 0)
  }
}

export const api = {
  me: () => request<Account>('/api/auth/me'),

  setupStatus: () => request<SetupStatus>('/api/setup'),

  setup: (username: string, password: string) =>
    request<Account>('/api/setup', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),

  login: (username: string, password: string) =>
    request<Account>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),

  logout: () => request<{ ok: boolean }>('/api/auth/logout', { method: 'POST' }),

  updateAccount: (username: string, password?: string) =>
    request<Account>('/api/account', {
      method: 'PUT',
      body: JSON.stringify(password ? { username, password } : { username }),
    }),

  refs: (page: number, perPage: number, query: string, domainID = 0) => {
    const params = new URLSearchParams({
      page: String(page),
      per_page: String(perPage),
    })
    if (query) {
      params.set('q', query)
    }
    if (domainID > 0) {
      params.set('domain_id', String(domainID))
    }
    return request<RefList>(`/api/refs?${params.toString()}`)
  },

  listLinks: (page: number, perPage: number, query: string, domainID = 0) => {
    const params = new URLSearchParams({
      page: String(page),
      per_page: String(perPage),
    })
    if (query) {
      params.set('q', query)
    }
    if (domainID > 0) {
      params.set('domain_id', String(domainID))
    }
    return request<LinkList>(`/api/links?${params.toString()}`)
  },

  createLink: (input: CreateLinkInput) =>
    request<Link>('/api/links', {
      method: 'POST',
      body: JSON.stringify(input),
    }),

  updateLink: (id: number, input: UpdateLinkInput) =>
    request<Link>(`/api/links/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(input),
    }),

  deleteLink: (id: number) =>
    request<{ ok: boolean }>(`/api/links/${id}`, {
      method: 'DELETE',
    }),

  listDomains: () => request<Domain[]>('/api/domains'),

  createDomain: (input: DomainInput) =>
    request<Domain>('/api/domains', {
      method: 'POST',
      body: JSON.stringify(input),
    }),

  updateDomain: (id: number, input: DomainInput) =>
    request<Domain>(`/api/domains/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(input),
    }),

  deleteDomain: (id: number) =>
    request<{ ok: boolean }>(`/api/domains/${id}`, {
      method: 'DELETE',
    }),

  settings: () => request<AppSettings>('/api/settings'),

  updateSettings: (settings: AppSettings) =>
    request<AppSettings>('/api/settings', {
      method: 'PUT',
      body: JSON.stringify(settings),
    }),

  ipSources: () => request<IPSource[]>('/api/settings/ip-sources'),
}

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message
  }
  return '请求失败，请稍后重试'
}
