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

export interface VersionResponse {
  version: string
}

export interface MembersResponse {
  members: Member[]
}

export type ExpenseKind = 'gift' | 'extra'
export type ExpenseCategory = 'deco' | 'transport' | 'drinks' | 'packaging' | 'other'
export type SplitMode = 'equal' | 'custom'

export interface Share {
  memberId: number
  shareCents: number
}

export interface PayerContribution {
  memberId: number
  paidCents: number
}

export interface Expense {
  id: number
  kind: ExpenseKind
  title: string
  amountCents: number
  payerId: number
  payerIds: number[]
  payerContributions: PayerContribution[]
  spentOn: string
  category?: ExpenseCategory
  notes?: string
  recipientMemberId?: number | null
  recipientMemberIds: number[]
  recipientName?: string
  url?: string
  hiddenFromMemberIds?: number[]
  shares: Share[]
}

export interface GiftsResponse {
  gifts: Expense[]
}

export interface ExpensesResponse {
  expenses: Expense[]
}

export interface GiftIdea {
  id: number
  title: string
  url?: string
  notes?: string
  recipientMemberId?: number | null
  recipientMemberIds: number[]
  recipientName?: string
  createdByMemberId?: number
  createdAt: string
  updatedAt: string
}

export interface GiftIdeasResponse {
  ideas: GiftIdea[]
}

export interface GiftIdeaPayload {
  title: string
  url: string
  notes: string
  recipientMemberId?: number | null
  recipientMemberIds?: number[]
  recipientName?: string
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
  payerIds: number[]
  spentOn: string
  notes: string
  category?: ExpenseCategory
  recipientMemberId?: number | null
  recipientMemberIds?: number[]
  recipientName?: string
  url?: string
  hiddenFromMemberIds?: number[]
  split: SplitPayload
}

export interface RecapBalance {
  member: Member
  paidCents: number
  owedCents: number
  reimbursedSentCents: number
  reimbursedReceivedCents: number
  balanceCents: number
}

export interface RecapSettlement {
  fromMemberId: number
  toMemberId: number
  amountCents: number
}

export interface Reimbursement {
  id: number
  fromMemberId: number
  toMemberId: number
  amountCents: number
  paidOn: string
  note: string
  createdByMemberId: number
  createdAt: string
}

export interface RecapTotals {
  expensesCents: number
  giftsCents: number
  extrasCents: number
  mealsCents: number
  giftCount: number
  extraCount: number
  mealCount: number
}

export interface RecapMeal {
  id: number
  dayId: number
  dayLabel: string
  dayDate?: string
  mealId: number
  mealLabel: string
  title: string
  memberId: number
  amountCents: number
  shares: Share[]
}

export interface RecapResponse {
  members: Member[]
  balances: RecapBalance[]
  settlements: RecapSettlement[]
  reimbursements: Reimbursement[]
  expenses: Expense[]
  meals: RecapMeal[]
  totals: RecapTotals
  hasHiddenGifts: boolean
}

export interface MealItem {
  id: number
  mealId: number
  title: string
  memberId?: number | null
  note?: string
  amountCents: number
  shares: Share[]
  done: boolean
  position: number
}

export interface MealItemPayload {
  title: string
  memberId?: number | null
  note?: string
  done?: boolean
  amountCents?: number
  split?: SplitPayload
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
