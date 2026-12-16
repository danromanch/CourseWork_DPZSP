<script setup lang="ts">
import { computed, ref } from 'vue'
import { dateKey } from '../format'

// days: map "YYYY-MM-DD" -> number of free places (0 = fully booked)
const props = defineProps<{ days: Record<string, number>; modelValue: string }>()
const emit = defineEmits<{ 'update:modelValue': [string]; month: [Date] }>()

const today = new Date()
const cursor = ref(new Date(today.getFullYear(), today.getMonth(), 1))
const monthName = computed(() => cursor.value.toLocaleDateString('uk-UA', { month: 'long', year: 'numeric' }))
const canPrev = computed(() => cursor.value > new Date(today.getFullYear(), today.getMonth(), 1))
const canNext = computed(() => cursor.value < new Date(today.getFullYear(), today.getMonth() + 2, 1))

const cells = computed(() => {
  const y = cursor.value.getFullYear(), m = cursor.value.getMonth()
  const lead = (new Date(y, m, 1).getDay() + 6) % 7 // Monday first
  const count = new Date(y, m + 1, 0).getDate()
  const out: ({ key: string; day: number } | null)[] = Array(lead).fill(null)
  for (let d = 1; d <= count; d++) out.push({ key: dateKey(new Date(y, m, d)), day: d })
  return out
})

function move(delta: number) {
  cursor.value = new Date(cursor.value.getFullYear(), cursor.value.getMonth() + delta, 1)
  emit('month', cursor.value)
}

const state = (key: string) => {
  if (!(key in props.days)) return 'none'
  return props.days[key] > 0 ? 'free' : 'full'
}
</script>

<template>
  <div>
    <div class="mb-3 flex items-center justify-between">
      <button class="btn-ghost" :disabled="!canPrev" @click="move(-1)">←</button>
      <div class="font-semibold capitalize">{{ monthName }}</div>
      <button class="btn-ghost" :disabled="!canNext" @click="move(1)">→</button>
    </div>
    <div class="grid grid-cols-7 gap-1 text-center text-xs text-slate-500">
      <div v-for="d in ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Нд']" :key="d" class="py-1">{{ d }}</div>
    </div>
    <div class="grid grid-cols-7 gap-1">
      <template v-for="(c, i) in cells" :key="i">
        <div v-if="!c" />
        <button v-else type="button" :disabled="state(c.key) !== 'free'"
          class="relative aspect-square rounded-lg border text-sm transition"
          :class="[
            modelValue === c.key ? 'border-emerald-600 bg-emerald-600 font-semibold text-white'
              : state(c.key) === 'free' ? 'border-emerald-200 bg-emerald-50 text-emerald-900 hover:bg-emerald-100'
              : state(c.key) === 'full' ? 'border-slate-200 bg-slate-100 text-slate-400 line-through'
              : 'border-transparent text-slate-300',
          ]"
          @click="emit('update:modelValue', c.key)">
          {{ c.day }}
        </button>
      </template>
    </div>
    <div class="mt-3 flex gap-4 text-xs text-slate-500">
      <span><i class="mr-1 inline-block h-3 w-3 rounded border border-emerald-200 bg-emerald-50 align-middle" />є вільні місця</span>
      <span><i class="mr-1 inline-block h-3 w-3 rounded border border-slate-200 bg-slate-100 align-middle" />усе заброньовано</span>
    </div>
  </div>
</template>
