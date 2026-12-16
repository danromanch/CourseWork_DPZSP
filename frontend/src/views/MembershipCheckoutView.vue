<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { api, ApiError } from '../api/client'
import type { Hall, MembershipPlan, PayCard, Section } from '../api/types'
import CardForm from '../components/CardForm.vue'
import { money } from '../format'

const props = defineProps<{ id: string }>()
const route = useRoute()
const today = new Date().toISOString().slice(0, 10)
const from = ref(typeof route.query.from === 'string' && route.query.from >= today ? route.query.from : today)
const plan = ref<MembershipPlan | null>(null)
const place = ref('')
const placeLink = ref('/catalog')
const card = reactive<PayCard>({ number: '', expiry: '', cvc: '', holder: '' })
const error = ref('')
const busy = ref(false)
const done = ref(false)

onMounted(async () => {
  const all = await Promise.all([api.get<MembershipPlan[]>('/membership-plans')])
  plan.value = all[0].find((p) => p.id === Number(props.id)) ?? null
  if (!plan.value) return
  if (plan.value.sectionId) {
    const s = await api.get<Section>(`/sections/${plan.value.sectionId}`)
    place.value = s.name
    placeLink.value = `/book/section/${s.id}`
  } else if (plan.value.hallId) {
    const h = await api.get<Hall>(`/halls/${plan.value.hallId}`)
    place.value = h.name
    placeLink.value = `/book/hall/${h.id}`
  }
})

const fromLabel = computed(() => new Date(from.value + 'T00:00:00').toLocaleDateString('uk-UA'))
const until = computed(() => new Date(+new Date(from.value + 'T00:00:00') + ((plan.value?.days ?? 1) - 1) * 864e5).toLocaleDateString('uk-UA'))

async function pay() {
  error.value = ''
  busy.value = true
  try {
    await api.post('/memberships', { planId: Number(props.id), from: from.value, card: { ...card } })
    done.value = true
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Помилка оплати'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-4xl">
    <p v-if="!plan" class="text-slate-500">Абонемент не знайдено. <RouterLink to="/catalog" class="underline">До каталогу</RouterLink></p>

    <div v-else-if="done" class="card mx-auto max-w-lg space-y-4 text-center">
      <div class="mx-auto flex h-16 w-16 items-center justify-center rounded-full bg-emerald-100 text-3xl text-emerald-700">✓</div>
      <h1 class="text-2xl font-bold">Абонемент оформлено</h1>
      <p class="text-slate-600">«{{ plan.name }}» · {{ place }}: знижка {{ plan.discountPercent }}% діє з {{ fromLabel }} по {{ until }}.</p>
      <div class="flex justify-center gap-3">
        <RouterLink :to="placeLink" class="btn">Забронювати зі знижкою</RouterLink>
        <RouterLink to="/cabinet" class="btn-ghost">Мої абонементи</RouterLink>
      </div>
    </div>

    <div v-else class="grid gap-6 md:grid-cols-5">
      <div class="card space-y-4 md:col-span-3">
        <h1 class="text-xl font-bold">Оплата абонемента</h1>
        <label class="block text-sm font-medium">Перша доба абонемента
          <input v-model="from" type="date" :min="today" class="input mt-1" />
        </label>
        <CardForm v-model="card" />
        <p v-if="error" class="rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</p>
        <button class="btn w-full py-3 text-base" :disabled="busy" @click="pay">{{ busy ? 'Обробка…' : `Сплатити ${money(plan.price)}` }}</button>
      </div>
      <aside class="card h-fit space-y-2 md:col-span-2">
        <h2 class="font-semibold">Абонемент</h2>
        <div class="font-medium">{{ plan.name }}</div>
        <div class="text-sm text-slate-600">{{ place }}</div>
        <div class="rounded-lg bg-slate-50 p-3 text-sm">−{{ plan.discountPercent }}% на всі бронювання · {{ plan.days }} днів: з {{ fromLabel }} по {{ until }}</div>
        <div class="flex items-baseline justify-between border-t border-slate-100 pt-3"><span class="text-slate-500">До сплати</span><span class="text-2xl font-bold">{{ money(plan.price) }}</span></div>
      </aside>
    </div>
  </div>
</template>
