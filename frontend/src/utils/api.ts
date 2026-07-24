import type {
  CreateQuestionResponse,
  Order,
  OrderDetailResponse,
  OrderStatus,
  Question,
  ScoredQuestion,
} from '../types'

type RequestOptions = Omit<RequestInit, 'body' | 'method'>
type RequestBody = unknown

export interface OrderFilters {
  status?: OrderStatus
  buyer?: string
  from?: string
  to?: string
}

export interface UpdateOrderStatusBody {
  status: OrderStatus
}

export interface CreateQuestionBody {
  sellerId?: string
  productId?: string
  body: string
}

export interface ReplyQuestionBody {
  sellerId: string
  body: string
}

// Resolves the backend base URL in three tiers:
// 1) an explicit VITE_API_BASE_URL override (for custom deployments/tests)
// 2) a localhost:8080 fallback for non-browser contexts (SSR, Node)
// 3) in the hosted preview, derive it from window.location by swapping
//    the frontend port (3000) for the backend port (8080) — this is what
//    lets the app work behind the HackerRank proxy without hardcoding hosts.
function getBackendBaseURL(): string {
  if (import.meta.env.VITE_API_BASE_URL) {
    return import.meta.env.VITE_API_BASE_URL
  }

  if (typeof window === 'undefined') {
    return 'http://localhost:8080/api'
  }

  const backendHost = window.location.host.replace('3000', '8080')
  return `${window.location.protocol}//${backendHost}/api`
}

export const API_BASE_URL = getBackendBaseURL()

async function request<TResponse>(path: string, options: RequestInit = {}): Promise<TResponse> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
    ...options,
  })

  const contentType = response.headers.get('content-type') || ''
  const data = contentType.includes('application/json')
    ? await response.json()
    : await response.text()

  if (!response.ok) {
    const message =
      typeof data === 'object' && data !== null && 'message' in data
        ? String((data as { message: unknown }).message)
        : typeof data === 'string' && data
          ? data
          : `Error ${response.status}: ${response.statusText}`
    throw new Error(message)
  }

  return data as TResponse
}

export const api = {
  get: <TResponse>(path: string, options?: RequestOptions) =>
    request<TResponse>(path, { ...options, method: 'GET' }),
  post: <TResponse>(path: string, body: RequestBody, options?: RequestOptions) =>
    request<TResponse>(path, {
      ...options,
      method: 'POST',
      body: JSON.stringify(body),
    }),
  put: <TResponse>(path: string, body: RequestBody, options?: RequestOptions) =>
    request<TResponse>(path, {
      ...options,
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  patch: <TResponse>(path: string, body: RequestBody, options?: RequestOptions) =>
    request<TResponse>(path, {
      ...options,
      method: 'PATCH',
      body: JSON.stringify(body),
    }),
  delete: <TResponse>(path: string, options?: RequestOptions) =>
    request<TResponse>(path, { ...options, method: 'DELETE' }),
}

export const healthCheck = () => api.get<string>('/health')

export function listSellerOrders(sellerId: string, filters: OrderFilters = {}) {
  const params = new URLSearchParams()
  if (filters.status) params.set('status', filters.status)
  if (filters.buyer) params.set('buyer', filters.buyer)
  if (filters.from) params.set('from', filters.from)
  if (filters.to) params.set('to', filters.to)

  const query = params.toString()
  return api.get<Order[]>(`/sellers/${sellerId}/orders${query ? `?${query}` : ''}`)
}

export function getOrder(orderId: string) {
  return api.get<OrderDetailResponse>(`/orders/${orderId}`)
}

export function updateOrderStatus(orderId: string, body: UpdateOrderStatusBody) {
  return api.patch<Order>(`/orders/${orderId}/status`, body)
}

export function createQuestion(orderId: string, body: CreateQuestionBody) {
  return api.post<CreateQuestionResponse>(`/orders/${orderId}/questions`, body)
}

export function replyQuestion(questionId: string, body: ReplyQuestionBody) {
  return api.post<Question>(`/questions/${questionId}/replies`, body)
}

export function resolveQuestion(questionId: string) {
  return api.patch<Question>(`/questions/${questionId}/resolve`, null)
}

export function listUnresolvedQuestions() {
  return api.get<ScoredQuestion[]>('/questions/unresolved')
}
