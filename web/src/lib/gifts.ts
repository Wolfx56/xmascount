import { matchesQuery } from '@/lib/search'
import type { Expense, Member } from '@/lib/types'

export type GiftSortMode = 'recipient' | 'payer'
export type GiftSearchScope = 'all' | 'title' | 'recipient' | 'payer'

const collator = new Intl.Collator('fr', { sensitivity: 'base' })

function memberName(members: Member[], id?: number | null): string {
  if (!id) return ''
  return members.find((member) => member.id === id)?.name ?? ''
}

function recipientNames(gift: Expense, members: Member[]): string[] {
  const ids = gift.recipientMemberIds?.length
    ? gift.recipientMemberIds
    : gift.recipientMemberId
      ? [gift.recipientMemberId]
      : []
  return ids.length > 0
    ? ids.map((id) => memberName(members, id)).sort(collator.compare)
    : [gift.recipientName ?? '']
}

function payerNames(gift: Expense, members: Member[]): string[] {
  const ids = gift.payerIds?.length ? gift.payerIds : [gift.payerId]
  return ids.map((id) => memberName(members, id))
}

/**
 * Filter gifts by title, notes, link, recipient or payer. The optional scope
 * narrows the search to one field group. The query ignores accents and case,
 * and an empty query returns the list untouched.
 */
export function filterGifts(
  gifts: Expense[],
  members: Member[],
  query: string,
  scope: GiftSearchScope = 'all',
): Expense[] {
  if (query.trim() === '') return gifts
  return gifts.filter((gift) => {
    const recipients = recipientNames(gift, members)
    const payers = payerNames(gift, members)

    switch (scope) {
      case 'title':
        return matchesQuery(query, gift.title)
      case 'recipient':
        return matchesQuery(query, ...recipients)
      case 'payer':
        return matchesQuery(query, ...payers)
      default:
        return matchesQuery(query, gift.title, gift.notes, gift.url, ...recipients, ...payers)
    }
  })
}

/**
 * Sort gifts by recipient (default) or payer, using French alphabetical order.
 * Gifts without a recipient fall to the end; then title and id keep the list
 * stable.
 */
export function sortGifts(
  gifts: Expense[],
  members: Member[],
  mode: GiftSortMode = 'recipient',
): Expense[] {
  return [...gifts].sort((a, b) => {
    const aKey = mode === 'recipient'
      ? recipientNames(a, members).join(', ')
      : payerNames(a, members).join(', ')
    const bKey = mode === 'recipient'
      ? recipientNames(b, members).join(', ')
      : payerNames(b, members).join(', ')

    const aEmpty = aKey.trim() === ''
    const bEmpty = bKey.trim() === ''
    if (aEmpty !== bEmpty) return aEmpty ? 1 : -1

    const byKey = collator.compare(aKey, bKey)
    if (byKey !== 0) return byKey

    const byTitle = collator.compare(a.title, b.title)
    if (byTitle !== 0) return byTitle

    return a.id - b.id
  })
}
