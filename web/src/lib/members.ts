import type { Member } from '@/lib/types'

const collator = new Intl.Collator('fr', { sensitivity: 'base' })

/** Normalize a string for accent-insensitive, case-insensitive search. */
export function normalizeText(value: string): string {
  return value
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLocaleLowerCase('fr')
    .trim()
}

/** Alphabetical order, active members first, then id for stability. */
export function compareMembers(a: Member, b: Member): number {
  if (a.active !== b.active) return a.active ? -1 : 1
  const byName = collator.compare(a.name, b.name)
  if (byName !== 0) return byName
  return a.id - b.id
}

export function sortMembers(members: Member[]): Member[] {
  return [...members].sort(compareMembers)
}

/** Filter members by name or email, ignoring accents and case. */
export function filterMembers(members: Member[], query: string): Member[] {
  const needle = normalizeText(query)
  if (!needle) return members
  return members.filter(
    (member) =>
      normalizeText(member.name).includes(needle) ||
      normalizeText(member.email).includes(needle),
  )
}
