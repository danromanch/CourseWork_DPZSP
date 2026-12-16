<script setup lang="ts">
import { RouterLink, RouterView, useRouter } from 'vue-router'
import { useAuth } from './stores/auth'

const auth = useAuth()
const router = useRouter()

function logout() {
  auth.logout()
  router.push('/')
}
</script>

<template>
  <header class="border-b border-slate-200 bg-white">
    <nav class="mx-auto flex max-w-6xl items-center justify-between px-4 py-3">
      <RouterLink to="/" class="text-lg font-bold text-emerald-700">SportBook</RouterLink>
      <div class="flex items-center gap-4 text-sm">
        <RouterLink to="/catalog" class="hover:text-emerald-700">Каталог</RouterLink>
        <template v-if="auth.isAuthed">
          <RouterLink to="/cabinet" class="hover:text-emerald-700">Кабінет</RouterLink>
          <RouterLink v-if="auth.isAdmin" to="/admin" class="hover:text-emerald-700">Адмінка</RouterLink>
          <button class="btn-ghost" @click="logout">Вийти</button>
        </template>
        <RouterLink v-else to="/login" class="btn">Увійти</RouterLink>
      </div>
    </nav>
  </header>
  <main class="mx-auto max-w-6xl px-4 py-6">
    <RouterView />
  </main>
</template>
