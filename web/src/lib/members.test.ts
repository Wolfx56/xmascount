import { describe, expect, it } from 'vitest'

import { filterMembers, normalizeText, sortMembers } from './members'
import type { Member } from './types'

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

describe('normalizeText', () => {
  it('ignores accents and case', () => {
    expect(normalizeText('  Élodie  ')).toBe('elodie')
    expect(normalizeText('Chloé')).toBe('chloe')
  })
})

describe('sortMembers', () => {
  it('sorts active members first, then by French name', () => {
    const members = [
      member({ id: 1, name: 'Zoé' }),
      member({ id: 2, name: 'Élodie' }),
      member({ id: 3, name: 'Alice', active: false }),
      member({ id: 4, name: 'alice' }),
    ]
    expect(sortMembers(members).map((m) => m.name)).toEqual(['alice', 'Élodie', 'Zoé', 'Alice'])
  })
})

describe('filterMembers', () => {
  it('searches by first name without accents', () => {
    const members = [
      member({ id: 1, name: 'Élodie' }),
      member({ id: 2, name: 'Alice', email: 'alice@example.com' }),
      member({ id: 3, name: 'Bob' }),
    ]
    expect(filterMembers(members, 'elodie').map((m) => m.name)).toEqual(['Élodie'])
    expect(filterMembers(members, 'ALICE').map((m) => m.name)).toEqual(['Alice'])
    expect(filterMembers(members, 'example.com').map((m) => m.name)).toEqual(['Alice'])
    expect(filterMembers(members, '')).toHaveLength(3)
  })
})
