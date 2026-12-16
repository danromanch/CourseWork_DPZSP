<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { api, ApiError } from '../api/client'
import type { Booking, PayCard, Quote } from '../api/types'
import CardForm from '../components/CardForm.vue'
import { longDate, money, timeOnly } from '../format'

const route = useRoute()
const quote = ref<Quote | null>(null)
const card = reactive<PayCard>({ number: '', expiry: '', cvc: '', holder: '' })
const error = ref('')
const busy = ref(false)
const done = ref<Booking | null>(null)
const loadError = ref('')

onMounted(async () => {
  try {
    quote.value = await api.get<Quote>(`/sessions/${route.query.session}/quote?tierId=${route.query.tier}`)
  } catch (e) {
    loadError.value = e instanceof ApiError ? e.message : 'Не вдалося завантажити бронювання'
  }
})

const usePoints = ref(false)
const spent = computed(() => (usePoints.value ? quote.value?.maxPoints ?? 0 : 0))
const toPay = computed(() => (quote.value?.price ?? 0) - spent.value)
const free = computed(() => quote.value !== null && toPay.value <= 0)

async function pay() {
  if (!quote.value) return
  error.value = ''
  busy.value = true
  try {
    done.value = await api.post<Booking>('/bookings', {
      sessionId: quote.value.session.id, tierId: quote.value.tier.id, usePoints: usePoints.value, card: free.value ? {} : { ...card },
    })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Помилка оплати'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-4xl">
    <p v-if="loadError" class="rounded-lg bg-red-50 p-4 text-red-700">{{ loadError }} <RouterLink to="/catalog" class="underline">До каталогу</RouterLink></p>

    <div v-else-if="done" class="card mx-auto max-w-lg space-y-4 text-center">
      <div class="mx-auto flex h-16 w-16 items-center justify-center rounded-full bg-emerald-100 text-3xl text-emerald-700">✓</div>
      <h1 class="text-2xl font-bold">Оплачено, бронювання підтверджено</h1>
      <div class="rounded-lg bg-slate-50 p-4 text-left text-sm">
        <div class="font-semibold">{{ done.sessionTitle }} · «{{ done.tierName }}»</div>
        <div class="text-slate-600">{{ longDate(done.startsAt) }}, {{ timeOnly(done.startsAt) }} · {{ done.hallName }}</div>
        <div class="mt-2">Вартість: <b>{{ money(done.price) }}</b><span v-if="done.paymentRef" class="text-slate-500"> · {{ done.paymentRef }}</span></div>
        <div v-if="done.pointsUsed" class="text-slate-600">Сплачено балами: {{ done.pointsUsed }}</div>
        <div v-if="done.pointsEarned" class="text-emerald-700">+{{ done.pointsEarned }} бонусних балів</div>
        <div v-if="done.priceBreakdown" class="mt-1 text-xs text-slate-500">{{ done.priceBreakdown }}</div>
      </div>
      <div class="flex justify-center gap-3">
        <RouterLink to="/cabinet" class="btn">Мої бронювання</RouterLink>
        <RouterLink to="/catalog" class="btn-ghost">Продовжити вибір</RouterLink>
      </div>
    </div>

    <div v-else-if="quote" class="grid gap-6 md:grid-cols-5">
      <div class="card space-y-4 md:col-span-3">
        <h1 class="text-xl font-bold">Оплата</h1>
        <label v-if="quote.maxPoints > 0" class="flex items-start gap-3 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm">
          <input v-model="usePoints" type="checkbox" class="mt-1 h-4 w-4" />
          <span>Оплатити бонусними балами: <b>−{{ quote.maxPoints }} балів</b> = −{{ money(quote.maxPoints) }} (1 бал = 1 грн)</span>
        </label>
        <CardForm v-if="!free" v-model="card" />
        <p v-else class="rounded-lg bg-emerald-50 p-4 text-sm text-emerald-800">Оплата карткою не потрібна: сума до сплати становить 0 грн.</p>
        <p v-if="error" class="rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</p>
        <button class="btn w-full py-3 text-base" :disabled="busy" @click="pay">
          {{ busy ? 'Обробка…' : free ? 'Підтвердити бронювання' : `Сплатити ${money(toPay)}` }}
        </button>
      </div>
      <aside class="card h-fit space-y-3 md:col-span-2">
        <h2 class="font-semibold">Ваше замовлення</h2>
        <div>
          <div class="font-medium">{{ quote.session.title }}</div>
          <div class="text-sm text-slate-600">{{ longDate(quote.session.startsAt) }}</div>
          <div class="text-sm text-slate-600">{{ timeOnly(quote.session.startsAt) }}–{{ timeOnly(quote.session.endsAt) }} · {{ quote.session.hallName }}</div>
        </div>
        <div class="rounded-lg bg-slate-50 p-3 text-sm">
          <div class="font-medium">Тариф «{{ quote.tier.name }}»</div>
          <div class="text-slate-600">{{ quote.tier.perks }}</div>
        </div>
        <ul class="list-inside list-disc text-xs text-slate-500"><li v-for="n in quote.notes" :key="n">{{ n }}</li></ul>
        <div class="flex items-baseline justify-between border-t border-slate-100 pt-3">
          <span class="text-slate-500">До сплати</span><span class="text-2xl font-bold">{{ money(toPay) }}</span>
        </div>
      </aside>
    </div>
  </div>
</template>
