import { matchesQuery } from '@/lib/search'
import type { GiftIdea, Member } from '@/lib/types'

export type IdeaSearchScope = 'all' | 'title' | 'recipient' | 'author'

function memberName(members: Member[], id?: number | null): string {
  if (!id) return ''
  return members.find((member) => member.id === id)?.name ?? ''
}

function recipientName(idea: GiftIdea, members: Member[]): string {
  const ids = idea.recipientMemberIds?.length
    ? idea.recipientMemberIds
    : idea.recipientMemberId
      ? [idea.recipientMemberId]
      : []
  if (ids.length > 0) {
    return ids.map((id) => memberName(members, id)).join(', ')
  }
  return idea.recipientName ?? ''
}

/**
 * Filter ideas by title, notes, recipient or author. The optional scope
 * narrows the search to one field group. The query ignores accents and case,
 * and an empty query returns the list untouched.
 */
export function filterIdeas(
  ideas: GiftIdea[],
  members: Member[],
  query: string,
  scope: IdeaSearchScope = 'all',
): GiftIdea[] {
  if (query.trim() === '') return ideas
  return ideas.filter((idea) => {
    const recipient = recipientName(idea, members)
    const author = memberName(members, idea.createdByMemberId)

    switch (scope) {
      case 'title':
        return matchesQuery(query, idea.title)
      case 'recipient':
        return matchesQuery(query, recipient)
      case 'author':
        return matchesQuery(query, author)
      default:
        return matchesQuery(query, idea.title, idea.notes, idea.url, recipient, author)
    }
  })
}
