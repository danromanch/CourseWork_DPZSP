<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api/client'
import type { Section, Session } from '../api/types'
import SessionList from '../components/SessionList.vue'
import { ages, levels, money } from '../format'

const props = defineProps<{ id: string }>()
const section = ref<Section | null>(null)
const sessions = ref<Session[]>([])

async function loadSessions() {
  sessions.value = await api.get<Session[]>(`/sessions?sectionId=${props.id}`)
}

onMounted(async () => {
  section.value = await api.get<Section>(`/sections/${props.id}`)
  await loadSessions()
})
</script>

<template>
  <div v-if="section" class="space-y-6">
    <div class="card">
      <span class="badge bg-emerald-100 text-emerald-800">{{ section.sport }}</span>
      <h1 class="mt-2 text-2xl font-bold">{{ section.name }}</h1>
      <p class="mt-2 text-slate-600">{{ section.description }}</p>
      <p class="mt-3 text-sm text-slate-500">
        {{ levels[section.level] ?? section.level }} · {{ ages[section.ageGroup] ?? section.ageGroup }} ·
        {{ section.hallName }}<span v-if="section.trainerName"> · тренер {{ section.trainerName }}</span> ·
        {{ money(section.price) }}
      </p>
    </div>
    <div class="card">
      <h2 class="mb-2 text-lg font-semibold">Розклад</h2>
      <SessionList :sessions="sessions" @booked="loadSessions" />
    </div>
  </div>
</template>
