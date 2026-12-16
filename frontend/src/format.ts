export const money = (v: number) => `${v.toFixed(2).replace(/\.00$/, '')} грн`

export const dateTime = (iso: string) =>
  new Date(iso).toLocaleString('uk-UA', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })

export const dateOnly = (iso: string) => new Date(iso).toLocaleDateString('uk-UA')

export const levels: Record<string, string> = { beginner: 'Початковий', intermediate: 'Середній', advanced: 'Просунутий' }
export const ages: Record<string, string> = { kids: 'Діти', teens: 'Підлітки', adults: 'Дорослі', seniors: 'Старше 55' }
export const tiers: Record<string, string> = { standard: 'Стандартна', premium: 'Преміум', corporate: 'Корпоративна' }
export const statuses: Record<string, string> = {
  pending: 'Очікує', confirmed: 'Підтверджено', cancelled: 'Скасовано', completed: 'Завершено',
}
export const statusClass: Record<string, string> = {
  pending: 'bg-amber-100 text-amber-800', confirmed: 'bg-emerald-100 text-emerald-800',
  cancelled: 'bg-slate-200 text-slate-600', completed: 'bg-sky-100 text-sky-800',
}

export const dateKey = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`

export const timeOnly = (iso: string) =>
  new Date(iso).toLocaleTimeString('uk-UA', { hour: '2-digit', minute: '2-digit' })

export const longDate = (iso: string) =>
  new Date(iso).toLocaleDateString('uk-UA', { weekday: 'long', day: 'numeric', month: 'long' })

export const sportNames: Record<string, string> = {
  swimming: 'Плавання', yoga: 'Йога', fitness: 'Фітнес', football: 'Футбол', tennis: 'Теніс',
}

// Ukrainian phone: +380501234567, 0501234567, with optional spaces, dashes and brackets. Empty is allowed.
export const validPhone = (p: string) => {
  const v = p.trim().replace(/[\s\-()]/g, '')
  return v === '' || /^(\+380|380|0)\d{9}$/.test(v)
}
export const phoneHint = 'Невірний номер телефону. Приклад: +380501234567 або 0501234567'
