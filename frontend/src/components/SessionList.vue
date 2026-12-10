<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, ApiError } from '../api/client'
import type { Booking, Quote, Session } from '../api/types'
import { useAuth } from '../stores/auth'
import { dateTime, money } from '../format'

defineProps<{ sessions: Session[] }>()
const emit = defineEmits<{ booked: [] }>()

const auth = useAuth()
const router = useRouter()
const quotes = reactive<Record<number, Quote>>({})
const message = ref('')
const error = ref('')
const busy = ref<number | null>(null)

async function showQuote(s: Session) {
  if (!auth.isAuthed || quotes[s.id]) return
  quotes[s.id] = await api.get<Quote>(`/sessions/${s.id}/quote`)
}

async function book(s: Session) {
  if (!auth.isAuthed) return router.push({ path: '/login', query: { next: router.currentRoute.value.fullPath } })
  error.value = message.value = ''
  busy.value = s.id
  try {
    const b = await api.post<Booking>('/bookings', { sessionId: s.id })
    message.value = `Бронювання #${b.id} підтверджено: ${money(b.price)}${b.pointsEarned ? `, +${b.pointsEarned} балів` : ''}`
    delete quotes[s.id]
    emit('booked')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Помилка'
  } finally {
    busy.value = null
  }
}
</script>

<template>
  <div>
    <p v-if="message" class="mb-3 rounded-lg bg-emerald-50 p-3 text-sm text-emerald-800">{{ message }}</p>
    <p v-if="error" class="mb-3 rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</p>
    <p v-if="!sessions.length" class="text-sm text-slate-500">Найближчих занять немає.</p>
    <ul class="divide-y divide-slate-100">
      <li v-for="s in sessions" :key="s.id" class="flex flex-wrap items-center justify-between gap-3 py-3" @mouseenter="showQuote(s)">
        <div>
          <div class="font-medium">{{ s.title }}</div>
          <div class="text-sm text-slate-500">{{ dateTime(s.startsAt) }} · {{ s.hallName }} · вільно {{ s.capacity - s.taken }}/{{ s.capacity }}</div>
          <div v-if="quotes[s.id]" class="text-xs text-slate-500">{{ quotes[s.id].notes.join(' · ') }}</div>
        </div>
        <div class="flex items-center gap-3">
          <div class="text-right">
            <div v-if="quotes[s.id] && quotes[s.id].price !== s.price" class="text-xs text-slate-400 line-through">{{ money(s.price) }}</div>
            <div class="font-semibold">{{ money(quotes[s.id]?.price ?? s.price) }}</div>
          </div>
          <button class="btn" :disabled="s.taken >= s.capacity || busy === s.id" @click="book(s)">
            {{ s.taken >= s.capacity ? 'Немає місць' : 'Забронювати' }}
          </button>
        </div>
      </li>
    </ul>
  </div>
</template>
