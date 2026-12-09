export type Role = 'admin' | 'member'

export interface Member {
  id: number
  name: string
  email: string
  color: string
  role: Role
  active: boolean
  createdAt: string
  keycloakLinked: boolean
}

export interface MeResponse {
  member: Member
  isAdmin: boolean
}

export interface MembersResponse {
  members: Member[]
}

export type GiftStatus = 'idea' | 'bought' | 'wrapped'
export type ExpenseKind = 'gift' | 'extra'
export type ExpenseCategory = 'deco' | 'transport' | 'drinks' | 'packaging' | 'other'
export type SplitMode = 'equal' | 'custom'

export interface Share {
  memberId: number
  shareCents: number
}

export interface Expense {
  id: number
  kind: ExpenseKind
  title: string
  amountCents: number
  payerId: number
  spentOn: string
  category?: ExpenseCategory
  notes?: string
  recipientMemberId?: number | null
  recipientName?: string
  url?: string
  status?: GiftStatus
  shares: Share[]
}

export interface GiftsResponse {
  gifts: Expense[]
}

export interface ExpensesResponse {
  expenses: Expense[]
}

export interface SplitEqual {
  mode: 'equal'
  memberIds: number[]
}

export interface SplitCustom {
  mode: 'custom'
  shares: Share[]
}

export type SplitPayload = SplitEqual | SplitCustom

export interface ExpensePayload {
  title: string
  amountCents: number
  payerId: number
  spentOn: string
  notes: string
  category?: ExpenseCategory
  recipientMemberId?: number | null
  recipientName?: string
  url?: string
  status?: GiftStatus
  split: SplitPayload
}

export interface RecapBalance {
  member: Member
  paidCents: number
  owedCents: number
  balanceCents: number
}

export interface RecapSettlement {
  fromMemberId: number
  toMemberId: number
  amountCents: number
}

export interface RecapTotals {
  expensesCents: number
  giftsCents: number
  extrasCents: number
  giftCount: number
  extraCount: number
}

export interface RecapResponse {
  members: Member[]
  balances: RecapBalance[]
  settlements: RecapSettlement[]
  expenses: Expense[]
  totals: RecapTotals
}

export interface MealItem {
  id: number
  mealId: number
  title: string
  memberId?: number | null
  note?: string
  done: boolean
  position: number
}

export interface Meal {
  id: number
  dayId: number
  label: string
  time?: string
  position: number
  items: MealItem[]
}

export interface MealDay {
  id: number
  date?: string
  label: string
  position: number
  meals: Meal[]
}

export interface MealDaysResponse {
  days: MealDay[]
}
