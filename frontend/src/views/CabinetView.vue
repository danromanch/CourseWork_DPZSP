<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { api, ApiError } from '../api/client'
import type { Booking, LoyaltyCard, Notification, PayCard, User, UserMembership } from '../api/types'
import CardForm from '../components/CardForm.vue'
import { useAuth } from '../stores/auth'
import { dateTime, money, phoneHint, validPhone, statusClass, statuses, tiers } from '../format'

const auth = useAuth()
const tab = ref<'bookings' | 'profile' | 'memberships' | 'loyalty' | 'notifications'>('bookings')
const bookings = ref<Booking[]>([])
const card = ref<LoyaltyCard | null>(null)
const notes = ref<Notification[]>([])
const profile = reactive({ name: '', phone: '', preferences: '' })
const info = ref('')
const error = ref('')

async function run(fn: () => Promise<unknown>, ok = '') {
  error.value = info.value = ''
  try {
    await fn()
    info.value = ok
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Помилка'
  }
}

const memberships = ref<UserMembership[]>([])
const isActive = (m: UserMembership) => new Date(m.validUntil) > new Date()
const period = (m: UserMembership) => `${new Date(m.validFrom).toLocaleDateString('uk-UA')} – ${new Date(+new Date(m.validUntil) - 864e5).toLocaleDateString('uk-UA')}`
const status = (m: UserMembership) => (new Date(m.validFrom) > new Date() ? 'Очікує початку' : isActive(m) ? 'Активний' : 'Завершено')

async function load() {
  ;[bookings.value, card.value, notes.value, memberships.value] = await Promise.all([
    api.get<Booking[]>('/bookings'), api.get<LoyaltyCard>('/loyalty'), api.get<Notification[]>('/notifications'),
    api.get<UserMembership[]>('/memberships'),
  ])
}

onMounted(async () => {
  await auth.load()
  Object.assign(profile, {
    name: auth.user?.name ?? '', phone: auth.user?.phone ?? '', preferences: auth.user?.preferences ?? '',
  })
  await load()
})

const cancel = (b: Booking) => run(async () => { await api.post(`/bookings/${b.id}/cancel`); await load() }, 'Бронювання скасовано')
const save = () => run(async () => {
  if (!validPhone(profile.phone)) throw new Error(phoneHint)
  auth.user = await api.put<User>('/me', profile) }, 'Профіль збережено')
const upgradeTier = ref<'premium' | 'corporate' | null>(null)
const payCard = reactive<PayCard>({ number: '', expiry: '', cvc: '', holder: '' })
const upgradePrice = { premium: 500, corporate: 1500 }
const toStandard = () => run(async () => {
  await api.post('/loyalty/upgrade', { tier: 'standard', card: {} })
  upgradeTier.value = null
  await load()
}, 'Повернуто стандартну картку')
const confirmUpgrade = () => run(async () => {
  await api.post('/loyalty/upgrade', { tier: upgradeTier.value, card: { ...payCard } })
  upgradeTier.value = null
  await load()
}, 'Картку лояльності оновлено')

async function readAll() {
  await api.post('/notifications/read')
  notes.value = await api.get<Notification[]>('/notifications')
}

function upload(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0]
  if (!f) return
  const fd = new FormData()
  fd.append('photo', f)
  run(async () => { auth.user = await api.post<User>('/me/photo', fd) }, 'Фото оновлено')
}

const cancellable = (b: Booking) => b.status === 'confirmed' || b.status === 'pending'
const unread = () => notes.value.filter((n) => !n.read).length
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center gap-4">
      <img v-if="auth.user?.photoUrl" :src="auth.user.photoUrl" class="h-16 w-16 rounded-full object-cover" alt="" />
      <div v-else class="flex h-16 w-16 items-center justify-center rounded-full bg-emerald-100 text-xl font-bold text-emerald-700">
        {{ auth.user?.name?.[0] }}
      </div>
      <div>
        <h1 class="text-2xl font-bold">{{ auth.user?.name }}</h1>
        <p v-if="card" class="text-sm text-slate-600">Картка: {{ tiers[card.tier] }} · {{ card.points }} балів</p>
      </div>
    </div>

    <div class="flex gap-2 border-b border-slate-200">
      <button v-for="[k, l] in [['bookings', 'Бронювання'], ['profile', 'Профіль'], ['memberships', 'Абонементи'], ['loyalty', 'Картка лояльності'], ['notifications', 'Сповіщення']] as const"
        :key="k" class="-mb-px border-b-2 px-3 py-2 text-sm" :class="tab === k ? 'border-emerald-600 font-semibold text-emerald-700' : 'border-transparent text-slate-600'"
        @click="tab = k">
        {{ l }}<span v-if="k === 'notifications' && unread()" class="badge ml-1 bg-red-100 text-red-700">{{ unread() }}</span>
      </button>
    </div>
    <p v-if="info" class="rounded-lg bg-emerald-50 p-3 text-sm text-emerald-800">{{ info }}</p>
    <p v-if="error" class="rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</p>

    <div v-if="tab === 'bookings'" class="card">
      <p v-if="!bookings.length" class="text-sm text-slate-500">Бронювань ще немає.</p>
      <ul class="divide-y divide-slate-100">
        <li v-for="b in bookings" :key="b.id" class="flex flex-wrap items-center justify-between gap-3 py-3">
          <div>
            <div class="font-medium">{{ b.sessionTitle }} <span class="text-sm font-normal text-slate-500">· «{{ b.tierName }}»</span></div>
            <div class="text-sm text-slate-500">{{ dateTime(b.startsAt) }} · {{ b.hallName }} · {{ money(b.price) }}<span v-if="b.pointsUsed"> · оплачено {{ b.pointsUsed }} балами</span><span v-if="b.pointsEarned"> · +{{ b.pointsEarned }} балів</span></div>
          </div>
          <div class="flex items-center gap-2">
            <span class="badge" :class="statusClass[b.status]">{{ statuses[b.status] }}</span>
            <button v-if="cancellable(b)" class="btn-danger" @click="cancel(b)">Скасувати</button>
          </div>
        </li>
      </ul>
    </div>

    <form v-if="tab === 'profile'" class="card max-w-lg space-y-3" @submit.prevent="save">
      <div><label class="label">Імʼя</label><input v-model="profile.name" class="input" required /></div>
      <div><label class="label">Телефон</label><input v-model="profile.phone" class="input" type="tel" placeholder="+380501234567" /></div>
      <div><label class="label">Вподобання (види спорту, зручний час)</label><textarea v-model="profile.preferences" class="input" rows="3" /></div>
      <div><label class="label">Фото</label><input type="file" accept="image/png,image/jpeg,image/webp" @change="upload" /></div>
      <button class="btn">Зберегти</button>
    </form>

    <div v-if="tab === 'memberships'" class="card">
      <p v-if="!memberships.length" class="text-slate-500">Абонементів немає. Їх можна придбати на сторінці бронювання залу чи секції.</p>
      <ul class="divide-y divide-slate-100">
        <li v-for="m in memberships" :key="m.id" class="flex items-center justify-between gap-3 py-3">
          <div>
            <div class="font-medium">{{ m.planName }} · {{ m.place }}</div>
            <div class="text-sm text-slate-500">−{{ m.discountPercent }}% на бронювання · {{ money(m.price) }} · {{ period(m) }}</div>
          </div>
          <span class="badge" :class="isActive(m) ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-100 text-slate-500'">{{ status(m) }}</span>
        </li>
      </ul>
    </div>

    <div v-if="tab === 'loyalty'" class="grid gap-4 md:grid-cols-2">
      <div class="card space-y-3">
        <h2 class="text-lg font-semibold">Ваша картка</h2>
        <p v-if="card" class="text-sm">Рівень: <b>{{ tiers[card.tier] }}</b> · {{ card.points }} балів</p>
        <p class="rounded-lg bg-emerald-50 p-2 text-sm text-emerald-800">1 бал = 1 грн. Бали можна витратити на сторінці оплати бронювання.</p>
        <ul class="space-y-1 text-sm text-slate-600">
          <li>Стандартна: 5% балів від суми бронювання</li>
          <li>Преміум: 10% балів і безкоштовний базовий тариф басейну</li>
          <li>Корпоративна: 7% балів</li>
        </ul>
        <p class="text-xs text-slate-500">Програма діє не в усіх залах і секціях; такі заклади позначені в каталозі «без бонусів».</p>
      </div>
      <div class="card space-y-3">
        <h2 class="text-lg font-semibold">Змінити рівень картки</h2>
        <div class="flex gap-2">
          <button class="btn" :disabled="card?.tier === 'premium'" @click="upgradeTier = 'premium'">Преміум — {{ upgradePrice.premium }} грн</button>
          <button class="btn-ghost" :disabled="card?.tier === 'corporate'" @click="upgradeTier = 'corporate'">Корпоративна — {{ upgradePrice.corporate }} грн</button>
          <button class="btn-ghost" :disabled="card?.tier === 'standard'" @click="toStandard">Стандартна — безкоштовно</button>
        </div>
        <div v-if="upgradeTier" class="space-y-3 border-t border-slate-100 pt-3">
          <CardForm v-model="payCard" />
          <div class="flex gap-2">
            <button class="btn" @click="confirmUpgrade">Сплатити {{ upgradePrice[upgradeTier] }} грн</button>
            <button class="btn-ghost" @click="upgradeTier = null">Скасувати</button>
          </div>
        </div>
      </div>
    </div>

    <div v-if="tab === 'notifications'" class="card">
      <div class="mb-3 flex justify-end"><button class="btn-ghost" @click="readAll">Позначити прочитаними</button></div>
      <p v-if="!notes.length" class="text-sm text-slate-500">Сповіщень немає.</p>
      <ul class="divide-y divide-slate-100">
        <li v-for="n in notes" :key="n.id" class="py-3" :class="n.read ? 'opacity-60' : ''">
          <div class="font-medium">{{ n.title }}</div>
          <div class="text-sm text-slate-600">{{ n.body }}</div>
          <div class="text-xs text-slate-400">{{ dateTime(n.createdAt) }}</div>
        </li>
      </ul>
    </div>
  </div>
</template>
