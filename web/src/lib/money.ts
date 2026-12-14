import type { PayerContribution, Share } from './types'

/**
 * Parses a French euro input ("12", "12,5", "12,50", "12.50 €") into cents.
 * Returns null for invalid or negative values.
 */
export function parseEuroToCents(input: string): number | null {
  let normalized = input
    .trim()
    .replace(/\s/g, '')
    .replace(/\u00a0/g, '')
    .replace(/€/g, '')
    .replace(',', '.')

  if (normalized === '' || normalized === '.') return null
  if (normalized.endsWith('.')) normalized += '00'
  if (!/^\d+(\.\d{1,2})?$/.test(normalized)) return null

  const [whole, fraction = ''] = normalized.split('.')
  const cents = Number(whole) * 100 + Number(fraction.padEnd(2, '0'))
  return Number.isSafeInteger(cents) ? cents : null
}

/** Formats cents as a French decimal input value, without the currency symbol. */
export function formatCentsForInput(cents: number): string {
  if (!Number.isFinite(cents)) return ''
  return (cents / 100).toFixed(2).replace('.', ',')
}

/**
 * Splits an amount equally. The remainder is distributed one cent at a time,
 * starting with the payer when they participate, then by ascending member id.
 * This mirrors the Go implementation in internal/domain/expense.go.
 */
export function splitEqually(amountCents: number, participantIds: number[], payerId: number): Share[] {
  const ids = [...new Set(participantIds.filter((id) => id > 0))]
  ids.sort((a, b) => {
    if (a === payerId) return -1
    if (b === payerId) return 1
    return a - b
  })

  if (amountCents <= 0 || ids.length === 0 || amountCents < ids.length) return []
  if (!Number.isSafeInteger(amountCents)) return []

  const base = Math.floor(amountCents / ids.length)
  let remainder = amountCents % ids.length
  return ids.map((memberId) => {
    const cents = base + (remainder > 0 ? 1 : 0)
    if (remainder > 0) remainder--
    return { memberId, shareCents: cents }
  })
}

/**
 * Splits the paid amount equally between one or two payers. For an odd cent,
 * the lower member ID receives the remainder.
 */
export function splitPaymentEqually(amountCents: number, payerIds: number[]): PayerContribution[] {
  const ids = [...payerIds].sort((a, b) => a - b)
  if (
    amountCents <= 0 ||
    !Number.isSafeInteger(amountCents) ||
    ids.length === 0 ||
    ids.length > 2 ||
    new Set(ids).size !== ids.length ||
    ids.some((id) => id <= 0)
  ) {
    return []
  }
  const base = Math.floor(amountCents / ids.length)
  let remainder = amountCents % ids.length
  return ids.map((memberId) => {
    const paidCents = base + (remainder > 0 ? 1 : 0)
    remainder = Math.max(0, remainder - 1)
    return { memberId, paidCents }
  })
}

export function sumShares(shares: Share[]): number {
  return shares.reduce((total, share) => total + share.shareCents, 0)
}

/**
 * Returns the largest amount that can still be paid from a debtor to a creditor.
 * Mirrors CanReimburse in internal/domain/recap.go.
 */
export function maxReimbursableCents(fromBalanceCents: number, toBalanceCents: number): number {
  if (fromBalanceCents >= 0 || toBalanceCents <= 0) return 0
  return Math.min(-fromBalanceCents, toBalanceCents)
}

export function sameShares(left: Share[], right: Share[]): boolean {
  if (left.length !== right.length) return false
  const sortedLeft = [...left].sort((a, b) => a.memberId - b.memberId)
  const sortedRight = [...right].sort((a, b) => a.memberId - b.memberId)
  return sortedLeft.every(
    (share, index) =>
      share.memberId === sortedRight[index].memberId &&
      share.shareCents === sortedRight[index].shareCents,
  )
}
