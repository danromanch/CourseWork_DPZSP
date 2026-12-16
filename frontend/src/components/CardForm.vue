<script setup lang="ts">
import { computed } from 'vue'
import type { PayCard } from '../api/types'

const card = defineModel<PayCard>({ required: true })

const digits = (v: string) => v.replace(/\D/g, '')

function onNumber(e: Event) {
  const v = digits((e.target as HTMLInputElement).value).slice(0, 16)
  card.value.number = v.replace(/(.{4})/g, '$1 ').trim()
}

function onExpiry(e: Event) {
  const v = digits((e.target as HTMLInputElement).value).slice(0, 4)
  card.value.expiry = v.length > 2 ? `${v.slice(0, 2)}/${v.slice(2)}` : v
}

function onCvc(e: Event) {
  card.value.cvc = digits((e.target as HTMLInputElement).value).slice(0, 3)
}

const brand = computed(() => (digits(card.value.number).startsWith('4') ? 'VISA' : ''))
</script>

<template>
  <div class="space-y-3">
    <div class="rounded-xl bg-gradient-to-br from-emerald-700 to-emerald-500 p-5 text-white shadow">
      <div class="flex items-center justify-between text-xs uppercase tracking-wider opacity-80">
        <span>Банківська картка</span><span class="font-bold">{{ brand }}</span>
      </div>
      <div class="mt-5 font-mono text-xl tracking-widest">{{ card.number || '•••• •••• •••• ••••' }}</div>
      <div class="mt-4 flex justify-between text-sm">
        <span class="uppercase">{{ card.holder || 'Імʼя власника' }}</span>
        <span class="font-mono">{{ card.expiry || 'MM/YY' }}</span>
      </div>
    </div>
    <div>
      <label class="label">Номер картки</label>
      <input :value="card.number" class="input font-mono" inputmode="numeric" autocomplete="cc-number" placeholder="0000 0000 0000 0000" @input="onNumber" />
    </div>
    <div class="grid grid-cols-2 gap-3">
      <div>
        <label class="label">Термін дії</label>
        <input :value="card.expiry" class="input font-mono" inputmode="numeric" placeholder="MM/YY" @input="onExpiry" />
      </div>
      <div>
        <label class="label">CVC</label>
        <input :value="card.cvc" class="input font-mono" inputmode="numeric" type="password" placeholder="•••" @input="onCvc" />
      </div>
    </div>
    <div>
      <label class="label">Власник картки</label>
      <input v-model="card.holder" class="input uppercase" autocomplete="cc-name" placeholder="OLENA KOVAL" />
    </div>
    <p class="rounded-lg bg-amber-50 p-3 text-xs text-amber-900">
      Це тестова оплата. Приймається лише картка <b class="font-mono">4111 1111 1111 1111</b> із будь-яким майбутнім терміном дії
      та будь-яким CVC із 3 цифр. Дані картки не зберігаються.
    </p>
  </div>
</template>
