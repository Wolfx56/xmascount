import { describe, expect, it } from 'vitest'

import {
  formatCentsForInput,
  parseEuroToCents,
  sameShares,
  splitEqually,
  sumShares,
} from './money'

describe('parseEuroToCents', () => {
  it('parses French and decimal inputs', () => {
    expect(parseEuroToCents('12')).toBe(1200)
    expect(parseEuroToCents('12,5')).toBe(1250)
    expect(parseEuroToCents('12,50')).toBe(1250)
    expect(parseEuroToCents('12.50 €')).toBe(1250)
    expect(parseEuroToCents(' 0,01 ')).toBe(1)
  })

  it('rejects invalid values', () => {
    expect(parseEuroToCents('')).toBeNull()
    expect(parseEuroToCents('abc')).toBeNull()
    expect(parseEuroToCents('-2')).toBeNull()
    expect(parseEuroToCents('12,345')).toBeNull()
  })
})

describe('formatCentsForInput', () => {
  it('formats cents with a French comma', () => {
    expect(formatCentsForInput(2499)).toBe('24,99')
    expect(formatCentsForInput(0)).toBe('0,00')
  })
})

describe('splitEqually', () => {
  it('gives the remainder to the payer first', () => {
    expect(splitEqually(2499, [2, 1], 1)).toEqual([
      { memberId: 1, shareCents: 1250 },
      { memberId: 2, shareCents: 1249 },
    ])
  })

  it('sorts by id when the payer is not a participant', () => {
    expect(splitEqually(10000, [4, 2, 3], 1)).toEqual([
      { memberId: 2, shareCents: 3334 },
      { memberId: 3, shareCents: 3333 },
      { memberId: 4, shareCents: 3333 },
    ])
  })

  it('deduplicates participants', () => {
    expect(splitEqually(100, [1, 1, 2], 1)).toHaveLength(2)
  })

  it('rejects an amount smaller than the number of participants', () => {
    expect(splitEqually(2, [1, 2, 3], 1)).toEqual([])
  })
})

describe('sumShares and sameShares', () => {
  const shares = [
    { memberId: 1, shareCents: 1250 },
    { memberId: 2, shareCents: 1249 },
  ]
  it('sums shares', () => {
    expect(sumShares(shares)).toBe(2499)
  })
  it('compares shares regardless of order', () => {
    expect(sameShares(shares, [...shares].reverse())).toBe(true)
    expect(sameShares(shares, [{ memberId: 1, shareCents: 2499 }])).toBe(false)
  })
})
