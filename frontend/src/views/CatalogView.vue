<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { api } from '../api/client'
import type { Hall, Section, Trainer } from '../api/types'
import { ages, levels, money, sportNames } from '../format'

const route = useRoute()
const router = useRouter()
const tab = computed<'sections' | 'halls' | 'trainers'>(() => (route.query.tab === 'halls' ? 'halls' : route.query.tab === 'trainers' ? 'trainers' : 'sections'))
const trainers = ref<Trainer[]>([])
const allSections = ref<Section[]>([])
const sectionsOf = (t: Trainer) => allSections.value.filter((s) => s.trainerId === t.id)
const sections = ref<Section[]>([])
const halls = ref<Hall[]>([])
const sports = ref<string[]>([])
const filter = reactive({ sport: '', level: '', age: '' })
const loading = ref(true)

async function loadSections() {
  const q = new URLSearchParams(Object.entries(filter).filter(([, v]) => v))
  sections.value = await api.get<Section[]>(`/sections?${q}`)
}

onMounted(async () => {
  ;[halls.value, sports.value, trainers.value, allSections.value] = await Promise.all([
    api.get<Hall[]>('/halls'), api.get<string[]>('/sports'), api.get<Trainer[]>('/trainers'), api.get<Section[]>('/sections'),
  ])
  await loadSections()
  loading.value = false
})
watch(filter, loadSections)

const setTab = (t: string) => router.replace({ path: '/catalog', query: { tab: t } })
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 class="text-3xl font-bold">Каталог</h1>
        <p class="text-slate-600">Оберіть секцію з тренером або орендуйте зал на потрібний час.</p>
      </div>
      <div class="inline-flex rounded-lg border border-slate-300 bg-white p-1 text-sm">
        <button class="rounded-md px-4 py-1.5" :class="tab === 'sections' ? 'bg-emerald-600 text-white' : 'text-slate-600'" @click="setTab('sections')">
          Секції <span class="opacity-70">({{ sections.length }})</span>
        </button>
        <button class="rounded-md px-4 py-1.5" :class="tab === 'halls' ? 'bg-emerald-600 text-white' : 'text-slate-600'" @click="setTab('halls')">
          Зали <span class="opacity-70">({{ halls.length }})</span>
        </button>
        <button class="rounded-md px-4 py-1.5" :class="tab === 'trainers' ? 'bg-emerald-600 text-white' : 'text-slate-600'" @click="setTab('trainers')">
          Тренери <span class="opacity-70">({{ trainers.length }})</span>
        </button>
      </div>
    </div>

    <template v-if="tab === 'sections'">
      <div class="grid gap-3 sm:grid-cols-3">
        <div>
          <label class="label">Вид спорту</label>
          <select v-model="filter.sport" class="input">
            <option value="">Усі</option>
            <option v-for="s in sports" :key="s" :value="s">{{ sportNames[s] ?? s }}</option>
          </select>
        </div>
        <div>
          <label class="label">Рівень підготовки</label>
          <select v-model="filter.level" class="input">
            <option value="">Усі</option>
            <option v-for="(l, k) in levels" :key="k" :value="k">{{ l }}</option>
          </select>
        </div>
        <div>
          <label class="label">Вікова категорія</label>
          <select v-model="filter.age" class="input">
            <option value="">Усі</option>
            <option v-for="(l, k) in ages" :key="k" :value="k">{{ l }}</option>
          </select>
        </div>
      </div>
      <p v-if="!loading && !sections.length" class="text-slate-500">Нічого не знайдено — змініть фільтри.</p>
      <ul class="space-y-3">
        <li v-for="s in sections" :key="s.id" class="card flex flex-wrap items-center justify-between gap-4">
          <div class="min-w-0 flex-1">
            <div class="mb-1 flex flex-wrap items-center gap-2">
              <span class="badge bg-emerald-100 text-emerald-800">{{ sportNames[s.sport] ?? s.sport }}</span>
              <span class="badge bg-slate-100 text-slate-600">{{ levels[s.level] ?? s.level }}</span>
              <span class="badge bg-slate-100 text-slate-600">{{ ages[s.ageGroup] ?? s.ageGroup }}</span>
              <span v-if="!s.loyaltyEnabled" class="badge bg-amber-100 text-amber-800">без бонусів</span>
            </div>
            <h2 class="text-lg font-semibold">{{ s.name }}</h2>
            <p class="text-sm text-slate-600">{{ s.description }}</p>
            <p class="mt-1 text-xs text-slate-500">{{ s.hallName }}<span v-if="s.trainerName"> · тренер {{ s.trainerName }}</span></p>
          </div>
          <div class="flex items-center gap-4">
            <div class="text-right"><div class="text-xs text-slate-500">від</div><div class="text-lg font-bold">{{ money(s.priceFrom) }}</div></div>
            <RouterLink :to="`/book/section/${s.id}`" class="btn">Бронювати</RouterLink>
          </div>
        </li>
      </ul>
    </template>

    <template v-else-if="tab === 'trainers'">
      <div class="grid gap-4 sm:grid-cols-2">
        <div v-for="t in trainers" :key="t.id" class="card">
          <div class="flex items-center gap-3">
            <div class="flex h-12 w-12 items-center justify-center rounded-full bg-emerald-100 text-lg font-bold text-emerald-700">{{ t.name[0] }}</div>
            <h2 class="text-lg font-semibold">{{ t.name }}</h2>
          </div>
          <p class="mt-3 text-sm text-slate-600">{{ t.bio }}</p>
          <div class="mt-3 space-y-2">
            <div v-for="s in sectionsOf(t)" :key="s.id" class="flex items-center justify-between gap-2 rounded-lg bg-slate-50 px-3 py-2 text-sm">
              <span>{{ s.name }} <span class="text-slate-500">· {{ s.hallName }}</span></span>
              <RouterLink :to="`/book/section/${s.id}`" class="text-emerald-700 hover:underline">Бронювати →</RouterLink>
            </div>
          </div>
        </div>
      </div>
    </template>

    <template v-else>
      <ul class="space-y-3">
        <li v-for="h in halls" :key="h.id" class="card flex flex-wrap items-center justify-between gap-4">
          <div class="min-w-0 flex-1">
            <div class="mb-1 flex flex-wrap items-center gap-2">
              <span class="badge bg-sky-100 text-sky-800">оренда по годинах</span>
              <span class="badge bg-slate-100 text-slate-600">до {{ h.capacity }} осіб</span>
              <span v-if="!h.loyaltyEnabled" class="badge bg-amber-100 text-amber-800">без бонусів</span>
            </div>
            <h2 class="text-lg font-semibold">{{ h.name }}</h2>
            <p class="text-sm text-slate-600">{{ h.description }}</p>
            <p class="mt-1 text-xs text-slate-500">{{ h.address }}</p>
          </div>
          <div class="flex items-center gap-4">
            <div class="text-right"><div class="text-xs text-slate-500">від</div><div class="text-lg font-bold">{{ money(h.priceFrom) }}<span class="text-xs font-normal text-slate-500"> / год</span></div></div>
            <RouterLink :to="`/book/hall/${h.id}`" class="btn">Бронювати</RouterLink>
          </div>
        </li>
      </ul>
    </template>
  </div>
</template>
