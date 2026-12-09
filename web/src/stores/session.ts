import { defineStore } from 'pinia'

import { ApiError, api, logout } from '@/lib/api'
import type { MeResponse, Member } from '@/lib/types'

interface SessionState {
  me: MeResponse | null
  loaded: boolean
  loading: boolean
  error: string | null
}

export const useSessionStore = defineStore('session', {
  state: (): SessionState => ({
    me: null,
    loaded: false,
    loading: false,
    error: null,
  }),
  getters: {
    member: (state): Member | null => state.me?.member ?? null,
    isAdmin: (state): boolean => state.me?.isAdmin ?? false,
  },
  actions: {
    async load(force = false): Promise<void> {
      if (this.loading) return
      if (this.loaded && !force) return
      this.loading = true
      try {
        this.me = await api.get<MeResponse>('/me')
        this.error = null
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          this.me = null
        } else {
          this.error = error instanceof Error ? error.message : 'Erreur inconnue'
          throw error
        }
      } finally {
        this.loaded = true
        this.loading = false
      }
    },
    async signOut(): Promise<void> {
      await logout()
    },
  },
})
