export type OrderStatus = 'pending' | 'shipped' | 'delivered' | 'cancelled'
export type QuestionStatus = 'open' | 'resolved'
export type ImportanceLevel = 'Critical' | 'High' | 'Medium' | 'Low'

export interface BuyerInfo {
  id: string
  name: string
  email: string
}

export interface OrderItem {
  productId: string
  name: string
  quantity: number
  unitPriceCents: number
}

export interface Order {
  id: string
  sellerId: string
  buyer: BuyerInfo
  status: OrderStatus
  createdAt: string
  items: OrderItem[]
}

export interface Reply {
  id: string
  questionId: string
  sellerId: string
  body: string
  createdAt: string
}

export interface Question {
  id: string
  orderId: string
  sellerId: string
  productId?: string
  body: string
  status: QuestionStatus
  createdAt: string
  resolvedAt?: string
  replies: Reply[]
}

export interface ScoreBreakdown {
  orderValuePoints: number
  waitingPoints: number
  keywordPoints: number
  productReferencePoints: number
}

export interface ImportanceScore {
  score: number
  level: ImportanceLevel
  breakdown: ScoreBreakdown
}

export interface ScoredQuestion {
  question: Question
  order: Order
  importance: ImportanceScore
}

export interface OrderDetailResponse {
  order: Order
  questions: Question[]
}

export interface CreateQuestionResponse {
  question: Question
  importance: ImportanceScore
}
