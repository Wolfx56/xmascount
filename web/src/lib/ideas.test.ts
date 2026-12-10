import { describe, expect, it } from 'vitest'

import { filterIdeas } from './ideas'
import type { GiftIdea, Member } from './types'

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

function idea(partial: Partial<GiftIdea> & { id: number; title: string }): GiftIdea {
  return {
    recipientMemberIds: [],
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    ...partial,
  }
}

const members = [
  member({ id: 1, name: 'Élodie' }),
  member({ id: 2, name: 'Alice' }),
  member({ id: 3, name: 'Bob' }),
]

const ideas = [
  idea({ id: 1, title: 'Écouteurs', notes: 'Bluetooth', recipientMemberIds: [2], createdByMemberId: 1 }),
  idea({ id: 2, title: 'Rallonge', url: 'https://example.com/rallonge', recipientName: 'Mamie', createdByMemberId: 2 }),
  idea({ id: 3, title: 'Livre de cuisine', notes: 'Italien', recipientMemberIds: [1, 3] }),
]

describe('filterIdeas', () => {
  it('returns the same list for an empty query', () => {
    expect(filterIdeas(ideas, members, '')).toBe(ideas)
  })

  it('searches by title and notes', () => {
    expect(filterIdeas(ideas, members, 'ecouteurs').map((i) => i.id)).toEqual([1])
    expect(filterIdeas(ideas, members, 'italien').map((i) => i.id)).toEqual([3])
  })

  it('searches by recipient, member or free text', () => {
    expect(filterIdeas(ideas, members, 'mamie').map((i) => i.id)).toEqual([2])
    expect(filterIdeas(ideas, members, 'livre').map((i) => i.id)).toEqual([3])
  })

  it('searches by author and link, without accents', () => {
    expect(filterIdeas(ideas, members, 'alice').map((i) => i.id)).toEqual([1, 2])
    expect(filterIdeas(ideas, members, 'elodie').map((i) => i.id)).toEqual([1, 3])
    expect(filterIdeas(ideas, members, 'rallonge').map((i) => i.id)).toEqual([2])
  })

  it('narrows the search to the title', () => {
    expect(filterIdeas(ideas, members, 'livre', 'title').map((i) => i.id)).toEqual([3])
    expect(filterIdeas(ideas, members, 'italien', 'title')).toEqual([])
    expect(filterIdeas(ideas, members, 'alice', 'title')).toEqual([])
  })

  it('narrows the search to the recipient', () => {
    expect(filterIdeas(ideas, members, 'alice', 'recipient').map((i) => i.id)).toEqual([1])
    expect(filterIdeas(ideas, members, 'bob', 'recipient').map((i) => i.id)).toEqual([3])
    expect(filterIdeas(ideas, members, 'mamie', 'recipient').map((i) => i.id)).toEqual([2])
    expect(filterIdeas(ideas, members, 'rallonge', 'recipient')).toEqual([])
  })

  it('narrows the search to the author', () => {
    expect(filterIdeas(ideas, members, 'alice', 'author').map((i) => i.id)).toEqual([2])
    expect(filterIdeas(ideas, members, 'elodie', 'author').map((i) => i.id)).toEqual([1])
    expect(filterIdeas(ideas, members, 'mamie', 'author')).toEqual([])
  })
})
