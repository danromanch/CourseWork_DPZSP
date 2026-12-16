<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { api, ApiError } from '../api/client'
import type { Booking, Hall, MembershipPlan, Promotion, Section, Session, Stats, Tier, Trainer } from '../api/types'
import CrudTable, { type Field } from '../components/CrudTable.vue'
import { ages, dateTime, levels, money, statusClass, statuses } from '../format'

type Tab = 'stats' | 'sections' | 'halls' | 'tiers' | 'plans' | 'trainers' | 'sessions' | 'promos' | 'bookings'
const tab = ref<Tab>('stats')
const tabs: [Tab, string][] = [
  ['stats', 'Звіти'], ['sections', 'Секції'], ['halls', 'Зали'], ['tiers', 'Тарифи'], ['plans', 'Абонементи'], ['trainers', 'Тренери'],
  ['sessions', 'Розклад'], ['promos', 'Акції'], ['bookings', 'Бронювання'],
]

const stats = ref<Stats | null>(null)
const halls = ref<Hall[]>([])
const trainers = ref<Trainer[]>([])
const sections = ref<Section[]>([])
const sessions = ref<Session[]>([])
const tiers = ref<Tier[]>([])
const plans = ref<MembershipPlan[]>([])
const promos = ref<Promotion[]>([])
const bookings = ref<Booking[]>([])
const error = ref('')

async function load() {
  ;[stats.value, halls.value, trainers.value, sections.value, sessions.value, promos.value, bookings.value, tiers.value, plans.value] = await Promise.all([
    api.get<Stats>('/admin/stats'), api.get<Hall[]>('/halls'), api.get<Trainer[]>('/trainers'),
    api.get<Section[]>('/sections'), api.get<Session[]>('/sessions'), api.get<Promotion[]>('/admin/promotions'),
    api.get<Booking[]>('/admin/bookings'), api.get<Tier[]>('/tiers'), api.get<MembershipPlan[]>('/membership-plans'),
  ])
}
onMounted(load)

const opts = <T extends { id: number }>(rows: T[], label: (r: T) => string) =>
  rows.map((r) => ({ value: r.id, label: label(r) }))
const kv = (o: Record<string, string>) => Object.entries(o).map(([value, label]) => ({ value, label }))

const hallFields: Field[] = [
  { key: 'name', label: 'Назва' }, { key: 'address', label: 'Адреса' },
  { key: 'description', label: 'Опис', optional: true }, { key: 'capacity', label: 'Місткість', type: 'number' },
  { key: 'loyaltyEnabled', label: 'Діє програма лояльності', type: 'bool' },
]
const trainerFields: Field[] = [{ key: 'name', label: 'Імʼя' }, { key: 'bio', label: 'Про тренера', optional: true }]
const sectionFields = computed<Field[]>(() => [
  { key: 'name', label: 'Назва' }, { key: 'sport', label: 'Вид спорту (swimming, yoga...)' },
  { key: 'level', label: 'Рівень', type: 'select', options: kv(levels) },
  { key: 'ageGroup', label: 'Вік', type: 'select', options: kv(ages) },
  { key: 'description', label: 'Опис', optional: true },
  { key: 'hallId', label: 'Зал', type: 'select', options: opts(halls.value, (h) => h.name) },
  { key: 'trainerId', label: 'Тренер', type: 'select', optional: true, options: opts(trainers.value, (t) => t.name) },
  { key: 'loyaltyEnabled', label: 'Діє програма лояльності', type: 'bool' },
])
const tierFields = computed<Field[]>(() => [
  { key: 'hallId', label: 'Зал (для оренди) — або залиште порожнім', type: 'select', optional: true, options: opts(halls.value, (h) => h.name) },
  { key: 'sectionId', label: 'Секція — або залиште порожнім', type: 'select', optional: true, options: opts(sections.value, (x) => x.name) },
  { key: 'name', label: 'Назва тарифу' }, { key: 'perks', label: 'Що входить', optional: true },
  { key: 'price', label: 'Ціна, грн (за заняття або за годину)', type: 'number' },
  { key: 'position', label: 'Порядок (0 — базовий)', type: 'number' },
])
const planFields = computed<Field[]>(() => [
  { key: 'hallId', label: 'Зал — або залиште порожнім', type: 'select', optional: true, options: opts(halls.value, (h) => h.name) },
  { key: 'sectionId', label: 'Секція — або залиште порожнім', type: 'select', optional: true, options: opts(sections.value, (x) => x.name) },
  { key: 'name', label: 'Назва абонемента' },
  { key: 'kind', label: 'Тип', type: 'select', options: [{ value: 'monthly', label: 'Місячний' }, { value: 'corporate', label: 'Корпоративний' }] },
  { key: 'price', label: 'Ціна, грн', type: 'number' },
  { key: 'days', label: 'Тривалість, днів', type: 'number' },
  { key: 'discountPercent', label: 'Знижка на бронювання, %', type: 'number' },
])
const planOwner = (p: MembershipPlan) =>
  p.hallId ? `зал «${halls.value.find((h) => h.id === p.hallId)?.name ?? p.hallId}»` : `секція «${sections.value.find((x) => x.id === p.sectionId)?.name ?? p.sectionId}»`
const tierOwner = (t: Tier) =>
  t.hallId ? `зал «${halls.value.find((h) => h.id === t.hallId)?.name ?? t.hallId}»` : `секція «${sections.value.find((x) => x.id === t.sectionId)?.name ?? t.sectionId}»`

const sess = reactive({ kind: 'section', sectionId: 0, hallId: 0, startsAt: '', endsAt: '', capacity: 10, title: '' })
async function addSession() {
  error.value = ''
  try {
    await api.post('/admin/sessions', {
      kind: sess.kind, title: sess.title, capacity: sess.capacity,
      sectionId: sess.kind === 'section' ? sess.sectionId : null, hallId: sess.kind === 'hall' ? sess.hallId : 0,
      startsAt: new Date(sess.startsAt).toISOString(), endsAt: new Date(sess.endsAt).toISOString(),
    })
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Помилка'
  }
}
async function delSession(id: number) {
  await api.del(`/admin/sessions/${id}`)
  await load()
}

const promo = reactive({ title: '', percent: 10 })
async function addPromo() {
  error.value = ''
  try {
    await api.post('/admin/promotions', promo)
    promo.title = ''
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Помилка'
  }
}
async function togglePromo(p: Promotion) {
  await api.post(`/admin/promotions/${p.id}/toggle`, { active: !p.active })
  await load()
}
async function cancelBooking(b: Booking) {
  await api.post(`/bookings/${b.id}/cancel`)
  await load()
}
</script>

<template>
  <div class="space-y-5">
    <h1 class="text-2xl font-bold">Адміністрування</h1>
    <div class="flex flex-wrap gap-2 border-b border-slate-200">
      <button v-for="[k, l] in tabs" :key="k" class="-mb-px border-b-2 px-3 py-2 text-sm"
        :class="tab === k ? 'border-emerald-600 font-semibold text-emerald-700' : 'border-transparent text-slate-600'" @click="tab = k">{{ l }}</button>
    </div>
    <p v-if="error" class="rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</p>

    <div v-if="tab === 'stats' && stats" class="grid gap-4 sm:grid-cols-3">
      <div class="card"><div class="text-sm text-slate-500">Користувачі</div><div class="text-3xl font-bold">{{ stats.users }}</div></div>
      <div class="card"><div class="text-sm text-slate-500">Активні бронювання</div><div class="text-3xl font-bold">{{ stats.bookings }}</div></div>
      <div class="card"><div class="text-sm text-slate-500">Дохід</div><div class="text-3xl font-bold">{{ money(stats.revenue) }}</div></div>
      <div class="card sm:col-span-3">
        <h3 class="mb-2 font-semibold">Найпопулярніші заняття</h3>
        <p v-if="!stats.topSections.length" class="text-sm text-slate-500">Даних ще немає.</p>
        <div v-for="t in stats.topSections" :key="t.name" class="mb-2">
          <div class="flex justify-between text-sm"><span>{{ t.name }}</span><span>{{ t.count }}</span></div>
          <div class="h-2 rounded bg-slate-100"><div class="h-2 rounded bg-emerald-500" :style="{ width: (t.count / stats.topSections[0].count) * 100 + '%' }" /></div>
        </div>
      </div>
    </div>

    <CrudTable v-if="tab === 'halls'" title="зал" path="/admin/halls" :fields="hallFields" :rows="halls" :display="(h: Hall) => `${h.name} — ${h.address} (${h.capacity})${h.loyaltyEnabled ? '' : ' · без бонусів'}`" @changed="load" />
    <CrudTable v-if="tab === 'trainers'" title="тренер" path="/admin/trainers" :fields="trainerFields" :rows="trainers" :display="(t: Trainer) => t.name" @changed="load" />
    <CrudTable v-if="tab === 'sections'" title="секція" path="/admin/sections" :fields="sectionFields" :rows="sections" :display="(s: Section) => `${s.name} · ${s.sport} · від ${money(s.priceFrom)}${s.loyaltyEnabled ? '' : ' · без бонусів'}`" @changed="load" />
    <CrudTable v-if="tab === 'plans'" title="абонемент" path="/admin/membership-plans" :fields="planFields" :rows="plans" :display="(p: MembershipPlan) => `${planOwner(p)} · ${p.name} · ${money(p.price)} · ${p.days} дн. · −${p.discountPercent}%`" @changed="load" />
    <CrudTable v-if="tab === 'tiers'" title="тариф" path="/admin/tiers" :fields="tierFields" :rows="tiers" :display="(t: Tier) => `${tierOwner(t)} · ${t.name} · ${money(t.price)} · ${t.perks}`" @changed="load" />

    <div v-if="tab === 'sessions'" class="grid gap-5 lg:grid-cols-3">
      <form class="card space-y-3" @submit.prevent="addSession">
        <h3 class="font-semibold">Нове заняття</h3>
        <div><label class="label">Тип</label>
          <select v-model="sess.kind" class="input"><option value="section">Секція</option><option value="hall">Оренда залу</option></select></div>
        <div v-if="sess.kind === 'section'"><label class="label">Секція</label>
          <select v-model.number="sess.sectionId" class="input" required><option :value="0" disabled>Оберіть</option><option v-for="s in sections" :key="s.id" :value="s.id">{{ s.name }}</option></select></div>
        <div v-else><label class="label">Зал</label>
          <select v-model.number="sess.hallId" class="input" required><option :value="0" disabled>Оберіть</option><option v-for="h in halls" :key="h.id" :value="h.id">{{ h.name }}</option></select></div>
        <div><label class="label">Початок</label><input v-model="sess.startsAt" type="datetime-local" class="input" required /></div>
        <div><label class="label">Кінець</label><input v-model="sess.endsAt" type="datetime-local" class="input" required /></div>
        <div><label class="label">Місць</label><input v-model.number="sess.capacity" type="number" min="1" class="input" /></div>
        <button class="btn">Додати</button>
      </form>
      <div class="card lg:col-span-2">
        <ul class="divide-y divide-slate-100">
          <li v-for="s in sessions" :key="s.id" class="flex items-center justify-between py-2 text-sm">
            <span>{{ dateTime(s.startsAt) }} · {{ s.title }} · {{ s.hallName }} · {{ s.taken }}/{{ s.capacity }}</span>
            <button class="btn-danger" @click="delSession(s.id)">Видалити</button>
          </li>
        </ul>
      </div>
    </div>

    <div v-if="tab === 'promos'" class="grid gap-5 lg:grid-cols-3">
      <form class="card space-y-3" @submit.prevent="addPromo">
        <h3 class="font-semibold">Нова акція</h3>
        <p class="text-xs text-slate-500">Усі користувачі отримають сповіщення.</p>
        <div><label class="label">Назва</label><input v-model="promo.title" class="input" required /></div>
        <div><label class="label">Знижка, %</label><input v-model.number="promo.percent" type="number" min="1" max="100" class="input" /></div>
        <button class="btn">Опублікувати</button>
      </form>
      <div class="card lg:col-span-2">
        <ul class="divide-y divide-slate-100">
          <li v-for="p in promos" :key="p.id" class="flex items-center justify-between py-2 text-sm">
            <span>{{ p.title }} — {{ p.percent }}%</span>
            <button class="btn-ghost" @click="togglePromo(p)">{{ p.active ? 'Вимкнути' : 'Увімкнути' }}</button>
          </li>
        </ul>
      </div>
    </div>

    <div v-if="tab === 'bookings'" class="card">
      <ul class="divide-y divide-slate-100">
        <li v-for="b in bookings" :key="b.id" class="flex flex-wrap items-center justify-between gap-2 py-2 text-sm">
          <span>#{{ b.id }} · {{ b.userEmail }} · {{ b.sessionTitle }} · {{ dateTime(b.startsAt) }} · {{ money(b.price) }}</span>
          <span class="flex items-center gap-2">
            <span class="badge" :class="statusClass[b.status]">{{ statuses[b.status] }}</span>
            <button v-if="b.status === 'confirmed' || b.status === 'pending'" class="btn-danger" @click="cancelBooking(b)">Скасувати</button>
          </span>
        </li>
      </ul>
    </div>
  </div>
</template>
