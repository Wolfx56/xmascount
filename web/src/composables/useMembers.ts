import { computed, ref } from 'vue'

import { api } from '@/lib/api'
import { sortMembers } from '@/lib/members'
import type { Member, MembersResponse } from '@/lib/types'

export function useMembers() {
  const members = ref<Member[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  let inFlight: Promise<void> | null = null

  async function load(force = false): Promise<void> {
    if (inFlight) return inFlight
    if (!force && members.value.length > 0) return

    loading.value = true
    inFlight = (async () => {
      try {
        const data = await api.get<MembersResponse>('/members')
        members.value = sortMembers(data.members)
        error.value = null
      } catch (err) {
        error.value = err instanceof Error ? err.message : 'Impossible de charger les membres.'
        throw err
      } finally {
        loading.value = false
        inFlight = null
      }
    })()
    return inFlight
  }

  const activeMembers = computed(() => members.value.filter((member) => member.active))
  const memberById = computed(() => new Map(members.value.map((member) => [member.id, member])))

  return { members, activeMembers, memberById, loading, error, load }
}
