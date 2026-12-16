<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiError } from '../api/client'
import { useAuth } from '../stores/auth'
import { phoneHint, validPhone } from '../format'

const auth = useAuth()
const router = useRouter()
const route = useRoute()
const mode = ref<'login' | 'register'>('login')
const form = reactive({ email: '', password: '', name: '', phone: '' })
const error = ref('')

async function submit() {
  error.value = ''
  if (mode.value === 'register' && !validPhone(form.phone)) {
    error.value = phoneHint
    return
  }
  try {
    if (mode.value === 'login') await auth.login(form.email, form.password)
    else await auth.register(form.email, form.password, form.name, form.phone)
    router.push((route.query.next as string) || '/')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Помилка'
  }
}
</script>

<template>
  <form class="card mx-auto max-w-sm space-y-3" @submit.prevent="submit">
    <h1 class="text-xl font-bold">{{ mode === 'login' ? 'Вхід' : 'Реєстрація' }}</h1>
    <template v-if="mode === 'register'">
      <div><label class="label">Імʼя</label><input v-model="form.name" class="input" required /></div>
      <div><label class="label">Телефон</label><input v-model="form.phone" class="input" type="tel" placeholder="+380501234567" /></div>
    </template>
    <div><label class="label">Email</label><input v-model="form.email" type="email" class="input" required /></div>
    <div><label class="label">Пароль (мін. 6 символів)</label><input v-model="form.password" type="password" class="input" required minlength="6" /></div>
    <p v-if="error" class="text-sm text-red-600">{{ error }}</p>
    <button class="btn w-full">{{ mode === 'login' ? 'Увійти' : 'Створити акаунт' }}</button>
    <button type="button" class="w-full text-sm text-emerald-700" @click="mode = mode === 'login' ? 'register' : 'login'">
      {{ mode === 'login' ? 'Немає акаунта? Зареєструватись' : 'Вже є акаунт? Увійти' }}
    </button>
    <p class="text-xs text-slate-500">Демо: client@sportbook.local / client123, admin@sportbook.local / admin123</p>
  </form>
</template>
