<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../api/client'
import type { Hall, Promotion, Section } from '../api/types'
import { money, sportNames } from '../format'

const sections = ref<Section[]>([])
const halls = ref<Hall[]>([])
const promos = ref<Promotion[]>([])

onMounted(async () => {
  ;[sections.value, halls.value, promos.value] = await Promise.all([
    api.get<Section[]>('/sections'), api.get<Hall[]>('/halls'), api.get<Promotion[]>('/promotions'),
  ])
})

const steps = [
  ['1', 'Оберіть заклад', 'Зал для оренди або секцію з тренером: плавання, йога, футбол, теніс, фітнес.'],
  ['2', 'Виберіть дату й час', 'У календарі видно всі вільні дні та години.'],
  ['3', 'Оберіть тариф', 'Для кожного залу й секції — свої тарифи: від базового до VIP.'],
  ['4', 'Сплатіть і тренуйтесь', 'Підтвердження одразу, нагадування — за добу до заняття.'],
]
</script>

<template>
  <div class="-mt-6 space-y-16 pb-8">
    <section class="relative overflow-hidden rounded-3xl bg-gradient-to-br from-emerald-700 via-emerald-600 to-teal-500 px-6 py-16 text-white shadow-lg sm:px-12 sm:py-24">
      <div class="max-w-2xl">
        <p v-if="promos.length" class="mb-4 inline-block rounded-full bg-white/20 px-4 py-1 text-sm">
          🔥 {{ promos[0].title }}: знижка {{ promos[0].percent }}% на всі бронювання
        </p>
        <h1 class="text-4xl font-extrabold leading-tight sm:text-5xl">Бронюйте спортивні зали та секції онлайн</h1>
        <p class="mt-5 text-lg text-emerald-50">
          Вільні дати й години — у календарі. Тарифи для кожного залу, бонусні бали за кожне заняття та миттєве підтвердження.
        </p>
        <div class="mt-8 flex flex-wrap gap-3">
          <RouterLink to="/catalog?tab=sections" class="rounded-lg bg-white px-6 py-3 font-semibold text-emerald-700 shadow hover:bg-emerald-50">Обрати секцію</RouterLink>
          <RouterLink to="/catalog?tab=halls" class="rounded-lg border border-white/60 px-6 py-3 font-semibold text-white hover:bg-white/10">Орендувати зал</RouterLink>
        </div>
      </div>
      <div class="mt-10 grid max-w-xl grid-cols-3 gap-4 text-center sm:absolute sm:bottom-10 sm:right-10 sm:mt-0 sm:w-72 sm:grid-cols-1 sm:text-left">
        <div><div class="text-3xl font-extrabold">{{ halls.length }}</div><div class="text-sm text-emerald-100">зали та майданчики</div></div>
        <div><div class="text-3xl font-extrabold">{{ sections.length }}</div><div class="text-sm text-emerald-100">секцій з тренерами</div></div>
        <div><div class="text-3xl font-extrabold">4</div><div class="text-sm text-emerald-100">тарифи на кожен заклад</div></div>
      </div>
    </section>

    <section>
      <h2 class="mb-6 text-2xl font-bold">Як це працює</h2>
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div v-for="s in steps" :key="s[0]" class="card">
          <div class="mb-3 flex h-9 w-9 items-center justify-center rounded-full bg-emerald-100 font-bold text-emerald-700">{{ s[0] }}</div>
          <h3 class="font-semibold">{{ s[1] }}</h3>
          <p class="mt-1 text-sm text-slate-600">{{ s[2] }}</p>
        </div>
      </div>
    </section>

    <section>
      <div class="mb-6 flex items-end justify-between">
        <h2 class="text-2xl font-bold">Популярні секції</h2>
        <RouterLink to="/catalog?tab=sections" class="text-sm text-emerald-700 hover:underline">Усі секції →</RouterLink>
      </div>
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div v-for="s in sections.slice(0, 3)" :key="s.id" class="card flex flex-col">
          <span class="badge self-start bg-emerald-100 text-emerald-800">{{ sportNames[s.sport] ?? s.sport }}</span>
          <h3 class="mt-3 font-semibold">{{ s.name }}</h3>
          <p class="mt-1 flex-1 text-sm text-slate-600">{{ s.description }}</p>
          <div class="mt-4 flex items-center justify-between">
            <span class="text-sm text-slate-500">від <b class="text-slate-900">{{ money(s.priceFrom) }}</b></span>
            <RouterLink :to="`/book/section/${s.id}`" class="btn">Бронювати</RouterLink>
          </div>
        </div>
      </div>
    </section>

    <section class="grid gap-6 lg:grid-cols-2">
      <div class="card">
        <h2 class="text-xl font-bold">Тарифи для кожного закладу</h2>
        <p class="mt-2 text-sm text-slate-600">
          У кожного залу й кожної секції свій набір із чотирьох тарифів: наприклад, у басейні — місце в групі, рушник і шафка,
          корекція техніки або персональний тренер. Оберіть рівень сервісу під свою ціль.
        </p>
        <ul class="mt-4 space-y-2 text-sm">
          <li><b>Базовий</b> — лише відвідування</li>
          <li><b>Стандарт</b> — додатковий інвентар або сервіс</li>
          <li><b>Преміум</b> — увага тренера й розширені можливості</li>
          <li><b>VIP</b> — максимум комфорту й персональний формат</li>
        </ul>
      </div>
      <div class="card">
        <h2 class="text-xl font-bold">Програма лояльності</h2>
        <p class="mt-2 text-sm text-slate-600">
          За кожне оплачене бронювання нараховуються бонусні бали. Рівень картки визначає відсоток балів та додаткові переваги.
        </p>
        <div class="mt-4 grid grid-cols-3 gap-3 text-center text-sm">
          <div class="rounded-lg bg-slate-100 p-3"><b>Стандартна</b><div class="text-slate-600">5% балів</div></div>
          <div class="rounded-lg bg-emerald-100 p-3"><b>Преміум</b><div class="text-slate-700">10% балів + безкоштовний базовий тариф басейну</div></div>
          <div class="rounded-lg bg-sky-100 p-3"><b>Корпоративна</b><div class="text-slate-700">7% балів</div></div>
        </div>
        <p class="mt-3 text-xs text-slate-500">Програма діє не в усіх закладах: позначка «без бонусів» вказана в каталозі.</p>
      </div>
    </section>

    <section class="rounded-2xl bg-slate-900 px-6 py-10 text-center text-white">
      <h2 class="text-2xl font-bold">Готові розпочати?</h2>
      <p class="mt-2 text-slate-300">Створіть акаунт за хвилину та забронюйте перше заняття.</p>
      <div class="mt-6 flex justify-center gap-3">
        <RouterLink to="/catalog" class="btn">До каталогу</RouterLink>
        <RouterLink to="/login" class="rounded-lg border border-white/40 px-4 py-2 text-sm hover:bg-white/10">Увійти</RouterLink>
      </div>
    </section>
  </div>
</template>
