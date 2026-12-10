<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../api/client'
import type { Hall, Promotion, Section, Session } from '../api/types'
import SessionList from '../components/SessionList.vue'
import { ages, levels, money } from '../format'

const sections = ref<Section[]>([])
const sports = ref<string[]>([])
const halls = ref<Hall[]>([])
const promos = ref<Promotion[]>([])
const hallSessions = ref<Session[]>([])
const filter = reactive({ sport: '', level: '', age: '' })
const hallId = ref(0)

async function loadSections() {
  const q = new URLSearchParams(Object.entries(filter).filter(([, v]) => v))
  sections.value = await api.get<Section[]>(`/sections?${q}`)
}

async function loadHallSessions() {
  const all = await api.get<Session[]>(`/sessions${hallId.value ? `?hallId=${hallId.value}` : ''}`)
  hallSessions.value = all.filter((s) => s.kind === 'hall').slice(0, 10)
}

onMounted(async () => {
  ;[sports.value, halls.value, promos.value] = await Promise.all([
    api.get<string[]>('/sports'), api.get<Hall[]>('/halls'), api.get<Promotion[]>('/promotions'),
  ])
  await Promise.all([loadSections(), loadHallSessions()])
})
watch(filter, loadSections)
watch(hallId, loadHallSessions)
</script>

<template>
  <div class="space-y-8">
    <div v-for="p in promos" :key="p.id" class="rounded-xl bg-emerald-600 p-4 text-white">
      <b>{{ p.title }}</b> — знижка {{ p.percent }}% на всі бронювання
    </div>

    <section>
      <h1 class="mb-4 text-2xl font-bold">Секції</h1>
      <div class="mb-4 grid gap-3 sm:grid-cols-3">
        <div>
          <label class="label">Вид спорту</label>
          <select v-model="filter.sport" class="input">
            <option value="">Усі</option>
            <option v-for="s in sports" :key="s" :value="s">{{ s }}</option>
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
      <p v-if="!sections.length" class="text-slate-500">Нічого не знайдено.</p>
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <RouterLink v-for="s in sections" :key="s.id" :to="`/sections/${s.id}`" class="card transition hover:shadow-md">
          <div class="mb-2 flex items-center justify-between">
            <span class="badge bg-emerald-100 text-emerald-800">{{ s.sport }}</span>
            <span class="font-semibold">{{ money(s.price) }}</span>
          </div>
          <h3 class="font-semibold">{{ s.name }}</h3>
          <p class="mt-1 line-clamp-2 text-sm text-slate-600">{{ s.description }}</p>
          <p class="mt-3 text-xs text-slate-500">
            {{ levels[s.level] ?? s.level }} · {{ ages[s.ageGroup] ?? s.ageGroup }}<br />
            {{ s.hallName }}<span v-if="s.trainerName"> · {{ s.trainerName }}</span>
          </p>
        </RouterLink>
      </div>
    </section>

    <section class="card">
      <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
        <h2 class="text-xl font-bold">Оренда залу</h2>
        <select v-model.number="hallId" class="input max-w-xs">
          <option :value="0">Усі зали</option>
          <option v-for="h in halls" :key="h.id" :value="h.id">{{ h.name }}</option>
        </select>
      </div>
      <SessionList :sessions="hallSessions" @booked="loadHallSessions" />
    </section>
  </div>
</template>
