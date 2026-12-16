<script setup lang="ts" generic="T extends { id: number }">
import { reactive, ref, watch } from 'vue'
import { api, ApiError } from '../api/client'

export interface Field { key: string; label: string; type?: 'text' | 'number' | 'select' | 'bool'; options?: { value: string | number; label: string }[]; optional?: boolean }

const props = defineProps<{ title: string; path: string; fields: Field[]; rows: T[]; display: (r: T) => string }>()
const emit = defineEmits<{ changed: [] }>()

const editing = ref<number | null>(null)
const form = reactive<Record<string, unknown>>({})
const error = ref('')

function reset() {
  editing.value = null
  for (const f of props.fields) {
    if (f.type === 'number') form[f.key] = 0
    else if (f.type === 'bool') form[f.key] = true
    else if (f.type === 'select') form[f.key] = f.optional ? null : (f.options?.[0]?.value ?? '')
    else form[f.key] = ''
  }
}
watch(() => props.fields, reset, { immediate: true })

function edit(r: T) {
  editing.value = r.id
  for (const f of props.fields) form[f.key] = (r as Record<string, unknown>)[f.key] ?? (f.type === 'number' ? 0 : '')
}

async function save() {
  error.value = ''
  try {
    if (editing.value) await api.put(`${props.path}/${editing.value}`, form)
    else await api.post(props.path, form)
    reset()
    emit('changed')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Помилка'
  }
}

async function remove(r: T) {
  if (!confirm('Видалити запис?')) return
  try {
    await api.del(`${props.path}/${r.id}`)
    emit('changed')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Помилка'
  }
}
</script>

<template>
  <div class="grid gap-5 lg:grid-cols-3">
    <form class="card space-y-3 lg:col-span-1" @submit.prevent="save">
      <h3 class="font-semibold">{{ editing ? 'Редагування' : 'Новий запис' }}: {{ title }}</h3>
      <div v-for="f in fields" :key="f.key">
        <label class="label">{{ f.label }}</label>
        <label v-if="f.type === 'bool'" class="flex items-center gap-2 text-sm"><input v-model="form[f.key]" type="checkbox" class="h-4 w-4" /> Так</label>
        <select v-else-if="f.type === 'select'" v-model="form[f.key]" class="input">
          <option v-if="f.optional" :value="null">—</option>
          <option v-for="o in f.options" :key="o.value" :value="o.value">{{ o.label }}</option>
        </select>
        <input v-else-if="f.type === 'number'" v-model.number="form[f.key]" type="number" step="any" class="input" required />
        <input v-else v-model="form[f.key]" type="text" class="input" :required="!f.optional" />
      </div>
      <p v-if="error" class="text-sm text-red-600">{{ error }}</p>
      <div class="flex gap-2">
        <button class="btn">Зберегти</button>
        <button v-if="editing" type="button" class="btn-ghost" @click="reset">Скасувати</button>
      </div>
    </form>
    <div class="card lg:col-span-2">
      <ul class="divide-y divide-slate-100">
        <li v-for="r in rows" :key="r.id" class="flex items-center justify-between gap-3 py-2 text-sm">
          <span>{{ display(r) }}</span>
          <span class="flex gap-2">
            <button class="btn-ghost" @click="edit(r)">Змінити</button>
            <button class="btn-danger" @click="remove(r)">Видалити</button>
          </span>
        </li>
      </ul>
    </div>
  </div>
</template>
