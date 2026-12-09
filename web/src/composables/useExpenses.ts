import { ref } from 'vue'

import { api } from '@/lib/api'
import type { Expense, ExpensesResponse, GiftStatus, GiftsResponse } from '@/lib/types'

export function useExpenses(kind: 'gift' | 'extra') {
  const expenses = ref<Expense[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const base = kind === 'gift' ? '/gifts' : '/expenses'

  async function load(category = ''): Promise<void> {
    loading.value = true
    try {
      const query = kind === 'extra' && category ? `?category=${encodeURIComponent(category)}` : ''
      if (kind === 'gift') {
        const data = await api.get<GiftsResponse>(`/gifts${query}`)
        expenses.value = data.gifts
      } else {
        const data = await api.get<ExpensesResponse>(`/expenses${query}`)
        expenses.value = data.expenses
      }
      error.value = null
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Impossible de charger les dépenses.'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function remove(id: number): Promise<void> {
    await api.delete(`${base}/${id}`)
    expenses.value = expenses.value.filter((expense) => expense.id !== id)
  }

  function filterByStatus(status: GiftStatus | 'all'): Expense[] {
    if (status === 'all') return expenses.value
    return expenses.value.filter((expense) => expense.status === status)
  }

  return { expenses, loading, error, load, remove, filterByStatus }
}
