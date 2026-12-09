import { describe, expect, it } from 'vitest'

import { filterGifts, sortGifts } from './gifts'
import type { Expense, Member } from './types'

function member(partial: Partial<Member> & { id: number; name: string }): Member {
  return {
    email: '',
    color: '#9E1B32',
    role: 'member',
    active: true,
    createdAt: '2026-01-01T00:00:00Z',
    keycloakLinked: false,
    ...partial,
  }
}

function gift(partial: Partial<Expense> & { id: number; title: string; payerId: number }): Expense {
  return {
    kind: 'gift',
    amountCents: 1000,
    spentOn: '2026-12-09',
    payerIds: [partial.payerId],
    payerContributions: [{ memberId: partial.payerId, paidCents: 1000 }],
    recipientMemberIds: partial.recipientMemberId ? [partial.recipientMemberId] : [],
    shares: [],
    ...partial,
  }
}

const members = [
  member({ id: 1, name: 'Élodie' }),
  member({ id: 2, name: 'Alice' }),
  member({ id: 3, name: 'Bob' }),
  member({ id: 4, name: 'Chloé' }),
]

describe('filterGifts', () => {
  const gifts = [
    gift({ id: 1, title: 'Coffret thé', payerId: 1, recipientMemberId: 2, notes: 'Bio' }),
    gift({ id: 2, title: 'Rallonge', payerId: 3, recipientName: 'Mamie', url: 'https://example.com/rallonge' }),
    gift({ id: 3, title: 'Livre', payerId: 2, recipientMemberId: 1 }),
  ]

  it('returns the same list for an empty query', () => {
    expect(filterGifts(gifts, members, '   ')).toBe(gifts)
  })

  it('searches by title and notes', () => {
    expect(filterGifts(gifts, members, 'thé').map((g) => g.id)).toEqual([1])
    expect(filterGifts(gifts, members, 'bio').map((g) => g.id)).toEqual([1])
  })

  it('searches by recipient, member or free text, without accents', () => {
    expect(filterGifts(gifts, members, 'elodie').map((g) => g.id)).toEqual([1, 3])
    expect(filterGifts(gifts, members, 'mamie').map((g) => g.id)).toEqual([2])
  })

  it('searches by payer and link', () => {
    expect(filterGifts(gifts, members, 'bob').map((g) => g.id)).toEqual([2])
    expect(filterGifts(gifts, members, 'rallonge').map((g) => g.id)).toEqual([2])
  })

  it('searches across shared payers and multiple recipients', () => {
    const shared = gift({
      id: 4,
      title: 'Jeu',
      payerId: 1,
      payerIds: [1, 2],
      recipientMemberIds: [3, 4],
    })
    expect(filterGifts([shared], members, 'bob', 'recipient')).toEqual([shared])
    expect(filterGifts([shared], members, 'chloe', 'recipient')).toEqual([shared])
    expect(filterGifts([shared], members, 'bob', 'payer')).toEqual([])
    expect(filterGifts([shared], members, 'alice', 'payer')).toEqual([shared])
  })

  it('narrows the search to the title', () => {
    expect(filterGifts(gifts, members, 'coffret', 'title').map((g) => g.id)).toEqual([1])
    expect(filterGifts(gifts, members, 'bio', 'title')).toEqual([])
    expect(filterGifts(gifts, members, 'bob', 'title')).toEqual([])
  })

  it('narrows the search to the recipient', () => {
    expect(filterGifts(gifts, members, 'elodie', 'recipient').map((g) => g.id)).toEqual([3])
    expect(filterGifts(gifts, members, 'mamie', 'recipient').map((g) => g.id)).toEqual([2])
    expect(filterGifts(gifts, members, 'coffret', 'recipient')).toEqual([])
  })

  it('narrows the search to the payer', () => {
    expect(filterGifts(gifts, members, 'bob', 'payer').map((g) => g.id)).toEqual([2])
    expect(filterGifts(gifts, members, 'elodie', 'payer').map((g) => g.id)).toEqual([1])
    expect(filterGifts(gifts, members, 'mamie', 'payer')).toEqual([])
  })
})

describe('sortGifts', () => {
  it('groups by recipient alphabetically by default', () => {
    const gifts = [
      gift({ id: 1, title: 'Zoé', payerId: 3, recipientMemberId: 1 }),
      gift({ id: 2, title: 'Alice', payerId: 1, recipientMemberId: 2 }),
      gift({ id: 3, title: 'Mamie', payerId: 2, recipientName: 'Mamie' }),
      gift({ id: 4, title: 'Sans destinataire', payerId: 1 }),
    ]
    expect(sortGifts(gifts, members).map((g) => g.id)).toEqual([2, 1, 3, 4])
  })

  it('sorts by payer when asked', () => {
    const gifts = [
      gift({ id: 1, title: 'A', payerId: 3, recipientMemberId: 1 }),
      gift({ id: 2, title: 'B', payerId: 1, recipientMemberId: 2 }),
      gift({ id: 3, title: 'C', payerId: 2, recipientMemberId: 3 }),
    ]
    expect(sortGifts(gifts, members, 'payer').map((g) => g.id)).toEqual([3, 1, 2])
  })

  it('keeps the same recipient together and sorted by title', () => {
    const gifts = [
      gift({ id: 1, title: 'B', payerId: 1, recipientMemberId: 2 }),
      gift({ id: 2, title: 'A', payerId: 1, recipientMemberId: 2 }),
    ]
    expect(sortGifts(gifts, members).map((g) => g.id)).toEqual([2, 1])
  })
})
