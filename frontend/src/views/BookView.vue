<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { api } from '../api/client'
import type { Booking, Hall, MembershipPlan, Section, Session, Tier, UserMembership } from '../api/types'
import MonthCalendar from '../components/MonthCalendar.vue'
import { useAuth } from '../stores/auth'
import { ages, dateKey, levels, longDate, money, sportNames, timeOnly } from '../format'

const props = defineProps<{ kind: string; id: string }>()
const auth = useAuth()
const router = useRouter()

const isHall = computed(() => props.kind === 'hall')
const section = ref<Section | null>(null)
const hall = ref<Hall | null>(null)
const tiers = ref<Tier[]>([])
const plans = ref<MembershipPlan[]>([])
const owned = ref<UserMembership[]>([])
const mode = ref<'single' | 'membership'>('single')
const ownedFor = (id: number) => owned.value.filter((m) => m.planId === id && new Date(m.validUntil) > new Date())
const lastDay = (iso: string) => new Date(+new Date(iso) - 864e5).toLocaleDateString('uk-UA')
const periodEnd = (days: number) => (pickedDate.value ? new Date(+new Date(pickedDate.value + 'T00:00:00') + (days - 1) * 864e5).toLocaleDateString('uk-UA') : '')
const startLabel = computed(() => (pickedDate.value ? new Date(pickedDate.value + 'T00:00:00').toLocaleDateString('uk-UA') : ''))
// in membership mode any upcoming day can be the first day
const anyDays = computed(() => {
  const m: Record<string, number> = {}
  const y = month.value.getFullYear(), mo = month.value.getMonth(), today = dateKey(new Date())
  for (let d = 1; d <= new Date(y, mo + 1, 0).getDate(); d++) { const k = dateKey(new Date(y, mo, d)); if (k >= today) m[k] = 1 }
  return m
})
const sessions = ref<Session[]>([])
const pickedDate = ref('')
const pickedSession = ref<number | null>(null)
const pickedTier = ref<number | null>(null)
const pickedPlan = ref<number | null>(null)
const month = ref(new Date(new Date().getFullYear(), new Date().getMonth(), 1))
const loading = ref(true)
const mine = ref(new Set<number>()) // sessions the user has already booked

const title = computed(() => (isHall.value ? hall.value?.name : section.value?.name) ?? '')
const hallName = computed(() => (isHall.value ? hall.value?.name : section.value?.hallName) ?? '')
const loyalty = computed(() => (isHall.value ? hall.value?.loyaltyEnabled : section.value?.loyaltyEnabled) ?? true)

async function loadSessions() {
  const from = month.value, to = new Date(from.getFullYear(), from.getMonth() + 1, 1)
  const q = new URLSearchParams({ from: dateKey(from), to: dateKey(to) })
  q.set(isHall.value ? 'hallId' : 'sectionId', props.id)
  if (isHall.value) q.set('kind', 'hall')
  sessions.value = await api.get<Session[]>(`/sessions?${q}`)
}

onMounted(async () => {
  if (isHall.value) {
    ;[hall.value, tiers.value] = await Promise.all([api.get<Hall>(`/halls/${props.id}`), api.get<Tier[]>(`/tiers?hallId=${props.id}`)])
  } else {
    ;[section.value, tiers.value] = await Promise.all([api.get<Section>(`/sections/${props.id}`), api.get<Tier[]>(`/tiers?sectionId=${props.id}`)])
  }
  plans.value = await api.get<MembershipPlan[]>(`/membership-plans?${isHall.value ? 'hallId' : 'sectionId'}=${props.id}`)
  pickedTier.value = tiers.value[0]?.id ?? null
  pickedPlan.value = plans.value[0]?.id ?? null
  if (auth.isAuthed) {
    const list = await api.get<Booking[]>('/bookings')
    owned.value = await api.get<UserMembership[]>('/memberships')
    mine.value = new Set(list.filter((b) => b.status === 'pending' || b.status === 'confirmed').map((b) => b.sessionId))
  }
  await loadSessions()
  const first = Object.keys(days.value).find((k) => days.value[k] > 0)
  if (first) pickedDate.value = first
  loading.value = false
})

function onMonth(d: Date) {
  month.value = d
  pickedDate.value = ''
  pickedSession.value = null
  loadSessions()
}

// "YYYY-MM-DD" -> free places that day
const days = computed(() => {
  const m: Record<string, number> = {}
  for (const s of sessions.value) {
    const k = dateKey(new Date(s.startsAt))
    m[k] = (m[k] ?? 0) + (s.capacity - s.taken)
  }
  return m
})
const slots = computed(() => sessions.value.filter((s) => dateKey(new Date(s.startsAt)) === pickedDate.value))
watch(pickedDate, () => (pickedSession.value = null))

const session = computed(() => sessions.value.find((s) => s.id === pickedSession.value) ?? null)
const plan = computed(() => plans.value.find((p) => p.id === pickedPlan.value) ?? null)
const tier = computed(() => tiers.value.find((t) => t.id === pickedTier.value) ?? null)
const hours = computed(() => (session.value ? Math.max((+new Date(session.value.endsAt) - +new Date(session.value.startsAt)) / 3.6e6, 1) : 1))
const total = computed(() => (tier.value ? tier.value.price * (isHall.value ? hours.value : 1) : 0))

function toCheckout() {
  const target = mode.value === 'single'
    ? { path: '/checkout', query: { session: String(pickedSession.value), tier: String(pickedTier.value) } }
    : { path: `/membership/${pickedPlan.value}`, query: { from: pickedDate.value } }
  if (!auth.isAuthed) router.push({ path: '/login', query: { next: router.resolve(target).fullPath } })
  else router.push(target)
}
</script>

<template>
  <div v-if="!loading" class="space-y-6">
    <RouterLink :to="`/catalog?tab=${isHall ? 'halls' : 'sections'}`" class="text-sm text-emerald-700 hover:underline">← До каталогу</RouterLink>
    <div class="card">
      <div class="flex flex-wrap items-center gap-2">
        <span v-if="section" class="badge bg-emerald-100 text-emerald-800">{{ sportNames[section.sport] ?? section.sport }}</span>
        <span v-else class="badge bg-sky-100 text-sky-800">оренда залу по годинах</span>
        <span v-if="section" class="badge bg-slate-100 text-slate-600">{{ levels[section.level] ?? section.level }} · {{ ages[section.ageGroup] ?? section.ageGroup }}</span>
        <span v-if="!loyalty" class="badge bg-amber-100 text-amber-800">програма лояльності не діє</span>
      </div>
      <h1 class="mt-2 text-2xl font-bold">{{ title }}</h1>
      <p class="mt-1 text-slate-600">{{ section?.description ?? hall?.description }}</p>
      <p class="mt-2 text-sm text-slate-500">{{ hallName }}<template v-if="hall"> · {{ hall.address }}</template><template v-if="section?.trainerName"> · тренер {{ section.trainerName }}</template></p>
    </div>

    <div class="grid gap-6 lg:grid-cols-5">
      <div class="space-y-6 lg:col-span-3">
        <div class="card flex gap-2 p-2">
          <button v-for="[k, l] in [['single', 'Бронювання на один день'], ['membership', 'Абонемент на період']] as const" :key="k" type="button"
            class="flex-1 rounded-lg px-3 py-2 text-sm font-medium transition"
            :class="mode === k ? 'bg-emerald-600 text-white' : 'text-slate-600 hover:bg-slate-100'" @click="mode = k">{{ l }}</button>
        </div>

        <div class="card">
          <h2 class="mb-3 font-semibold">{{ mode === 'single' ? '1. Оберіть дату' : '1. Оберіть першу добу абонемента' }}</h2>
          <MonthCalendar v-model="pickedDate" :days="mode === 'single' ? days : anyDays" @month="onMonth" />
        </div>

        <div v-if="mode === 'single'" class="card">
          <h2 class="mb-3 font-semibold">2. Оберіть час <span v-if="pickedDate" class="font-normal text-slate-500">— {{ longDate(pickedDate) }}</span></h2>
          <p v-if="!pickedDate" class="text-sm text-slate-500">Спершу оберіть дату в календарі.</p>
          <div v-else class="grid grid-cols-2 gap-2 sm:grid-cols-3">
            <button v-for="s in slots" :key="s.id" type="button" :disabled="s.taken >= s.capacity || mine.has(s.id)"
              class="rounded-lg border px-3 py-2 text-left text-sm transition"
              :class="pickedSession === s.id ? 'border-emerald-600 bg-emerald-600 text-white'
                : mine.has(s.id) ? 'cursor-not-allowed border-emerald-200 bg-emerald-50 text-emerald-700'
                : s.taken >= s.capacity ? 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 line-through'
                : 'border-slate-300 bg-white hover:border-emerald-500'"
              @click="pickedSession = s.id">
              <div class="font-semibold">{{ timeOnly(s.startsAt) }}–{{ timeOnly(s.endsAt) }}</div>
              <div class="text-xs opacity-80">{{ mine.has(s.id) ? '✓ вже заброньовано вами' : isHall ? (s.taken >= s.capacity ? 'зайнято' : 'вільно') : `вільно ${s.capacity - s.taken}/${s.capacity}` }}</div>
            </button>
          </div>
        </div>

        <div v-if="mode === 'membership'" class="card">
          <h2 class="mb-1 font-semibold">2. Оберіть абонемент</h2>
          <p class="mb-3 text-sm text-slate-500">Абонемент діє тільки в цьому {{ isHall ? 'залі' : 'занятті' }} і дає знижку на бронювання в обраний період. Разове бронювання на один день — у режимі «Бронювання на один день».</p>
          <p v-if="!plans.length" class="text-sm text-slate-500">Для цього закладу абонементів немає.</p>
          <div class="grid gap-3 sm:grid-cols-2">
            <label v-for="pl in plans" :key="pl.id" class="cursor-pointer rounded-xl border p-4 transition"
              :class="pickedPlan === pl.id ? 'border-emerald-600 bg-emerald-50 ring-2 ring-emerald-200' : 'border-slate-200 bg-white hover:border-emerald-400'">
              <input v-model="pickedPlan" type="radio" :value="pl.id" class="sr-only" />
              <div class="flex items-baseline justify-between"><span class="font-semibold">{{ pl.name }}</span><span class="font-bold">{{ money(pl.price) }}</span></div>
              <p class="mt-1 text-sm text-slate-600">−{{ pl.discountPercent }}% на бронювання · {{ pl.days }} днів · {{ pl.kind === 'corporate' ? 'корпоративний' : 'місячний' }}</p>
              <p v-if="pickedDate" class="mt-1 text-sm font-medium text-slate-800">З {{ startLabel }} по {{ periodEnd(pl.days) }}</p>
              <p v-for="m in ownedFor(pl.id)" :key="m.id" class="mt-1 text-xs text-emerald-700">✓ уже є: {{ new Date(m.validFrom).toLocaleDateString('uk-UA') }} – {{ lastDay(m.validUntil) }}</p>
            </label>
          </div>
        </div>

        <div v-if="mode === 'single'" class="card">
          <h2 class="mb-3 font-semibold">3. Оберіть тариф</h2>
          <div class="grid gap-3 sm:grid-cols-2">
            <label v-for="t in tiers" :key="t.id" class="cursor-pointer rounded-xl border p-4 transition"
              :class="pickedTier === t.id ? 'border-emerald-600 bg-emerald-50 ring-2 ring-emerald-200' : 'border-slate-200 bg-white hover:border-emerald-400'">
              <input v-model="pickedTier" type="radio" :value="t.id" class="sr-only" />
              <div class="flex items-baseline justify-between">
                <span class="font-semibold">{{ t.name }}</span>
                <span class="font-bold">{{ money(t.price) }}<span v-if="isHall" class="text-xs font-normal text-slate-500">/год</span></span>
              </div>
              <p class="mt-1 text-sm text-slate-600">{{ t.perks }}</p>
            </label>
          </div>
        </div>
      </div>

      <aside class="lg:col-span-2">
        <div class="card sticky top-4 space-y-3">
          <h2 class="font-semibold">{{ mode === 'single' ? 'Ваше бронювання' : 'Ваш абонемент' }}</h2>
          <dl v-if="mode === 'single'" class="space-y-1 text-sm">
            <div class="flex justify-between"><dt class="text-slate-500">Заклад</dt><dd class="text-right">{{ title }}</dd></div>
            <div class="flex justify-between"><dt class="text-slate-500">Дата</dt><dd>{{ session ? longDate(session.startsAt) : '—' }}</dd></div>
            <div class="flex justify-between"><dt class="text-slate-500">Час</dt><dd>{{ session ? `${timeOnly(session.startsAt)}–${timeOnly(session.endsAt)}` : '—' }}</dd></div>
            <div class="flex justify-between"><dt class="text-slate-500">Тариф</dt><dd>{{ tier?.name ?? '—' }}</dd></div>
          </dl>
          <dl v-else class="space-y-1 text-sm">
            <div class="flex justify-between"><dt class="text-slate-500">Заклад</dt><dd class="text-right">{{ title }}</dd></div>
            <div class="flex justify-between"><dt class="text-slate-500">Початок</dt><dd>{{ startLabel || '—' }}</dd></div>
            <div class="flex justify-between"><dt class="text-slate-500">Кінець</dt><dd>{{ plan && pickedDate ? periodEnd(plan.days) : '—' }}</dd></div>
            <div class="flex justify-between"><dt class="text-slate-500">Абонемент</dt><dd>{{ plan?.name ?? '—' }}</dd></div>
            <div class="flex justify-between"><dt class="text-slate-500">Знижка</dt><dd>{{ plan ? `−${plan.discountPercent}%` : '—' }}</dd></div>
          </dl>
          <div class="flex items-baseline justify-between border-t border-slate-100 pt-3">
            <span class="text-slate-500">{{ mode === 'single' ? 'Орієнтовна сума' : 'До сплати' }}</span>
            <span class="text-2xl font-bold">{{ money(mode === 'single' ? total : (plan?.price ?? 0)) }}</span>
          </div>
          <p v-if="mode === 'single'" class="text-xs text-slate-500">Остаточна сума з урахуванням акцій і картки лояльності буде показана на сторінці оплати.</p>
          <button class="btn w-full" :disabled="mode === 'single' ? (!session || !tier) : (!plan || !pickedDate)" @click="toCheckout">{{ auth.isAuthed ? 'Перейти до оплати' : 'Увійти й оплатити' }}</button>
        </div>
      </aside>
    </div>
  </div>
</template>
