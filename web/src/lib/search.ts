import { normalizeText } from './members'

/**
 * Report whether any value contains the query, ignoring accents and case.
 * An empty query always matches, so callers can filter without a branch.
 */
export function matchesQuery(
  query: string,
  ...values: Array<string | null | undefined>
): boolean {
  const needle = normalizeText(query)
  if (!needle) return true
  return values.some((value) => normalizeText(value ?? '').includes(needle))
}
