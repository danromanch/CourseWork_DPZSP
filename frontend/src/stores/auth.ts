import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api, tokenStore } from '../api/client'
import type { User } from '../api/types'

export const useAuth = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const isAuthed = computed(() => user.value !== null)
  const isAdmin = computed(() => user.value?.role === 'admin')

  async function load() {
    if (!tokenStore.get()) return
    try {
      user.value = await api.get<User>('/me')
    } catch {
      tokenStore.clear()
    }
  }

  async function login(email: string, password: string) {
    const r = await api.post<{ token: string; user: User }>('/auth/login', { email, password })
    tokenStore.set(r.token)
    user.value = r.user
  }

  async function register(email: string, password: string, name: string, phone: string) {
    const r = await api.post<{ token: string; user: User }>('/auth/register', { email, password, name, phone })
    tokenStore.set(r.token)
    user.value = r.user
  }

  function logout() {
    tokenStore.clear()
    user.value = null
  }

  return { user, isAuthed, isAdmin, load, login, register, logout }
})
