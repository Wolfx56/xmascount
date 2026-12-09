import { ref } from 'vue'

import { api } from '@/lib/api'
import type { GiftIdea, GiftIdeaPayload, GiftIdeasResponse } from '@/lib/types'

export function useGiftIdeas() {
  const ideas = ref<GiftIdea[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function load(): Promise<void> {
    loading.value = true
    try {
      const data = await api.get<GiftIdeasResponse>('/gift-ideas')
      ideas.value = data.ideas
      error.value = null
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Impossible de charger les idées cadeaux.'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function save(payload: GiftIdeaPayload, id?: number): Promise<GiftIdea> {
    const saved = id
      ? await api.patch<GiftIdea>(`/gift-ideas/${id}`, payload)
      : await api.post<GiftIdea>('/gift-ideas', payload)
    const index = ideas.value.findIndex((idea) => idea.id === saved.id)
    if (index >= 0) {
      ideas.value[index] = saved
    } else {
      ideas.value = [saved, ...ideas.value]
    }
    return saved
  }

  async function remove(id: number): Promise<void> {
    await api.delete(`/gift-ideas/${id}`)
    ideas.value = ideas.value.filter((idea) => idea.id !== id)
  }

  return { ideas, loading, error, load, save, remove }
}
