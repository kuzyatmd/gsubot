<script setup lang="ts">
import { computed } from 'vue'
import type { Week as WeekModel } from '@/vue/Schedule/Week'
import { Day as DayModel } from '@/vue/Schedule/Day'
import type { ViewMode } from '@/vue/Schedule/ScheduleFilter'
import Day from '@/vue/Schedule/Day.vue'

const props = withDefaults(
  defineProps<{
    week: WeekModel
    mode?: ViewMode
    selectedDay?: string
  }>(),
  {
    mode: 'daily',
    selectedDay: 'Пн',
  }
)

const emit = defineEmits<{
  (e: 'select-day', shortName: string): void
}>()

const ALL_DAYS = [
  { shortName: 'Пн', fullName: 'Понедельник' },
  { shortName: 'Вт', fullName: 'Вторник' },
  { shortName: 'Ср', fullName: 'Среда' },
  { shortName: 'Чт', fullName: 'Четверг' },
  { shortName: 'Пт', fullName: 'Пятница' },
  { shortName: 'Сб', fullName: 'Суббота' },
]

// Собираем полную неделю Пн–Сб, подставляя пустой Day, если на этот день с бэкенда пар не пришло
const normalizedDays = computed<DayModel[]>(() => {
  return ALL_DAYS.map(({ shortName, fullName }) => {
    const existing = props.week.days.find((d) => d.shortName === shortName)
    return existing ?? new DayModel(shortName, fullName, [])
  })
})

const visibleDays = computed(() => {
  if (props.mode === 'daily') {
    const found = normalizedDays.value.find((d) => d.shortName === props.selectedDay)
    return found ? [found] : [normalizedDays.value[0]]
  }
  return normalizedDays.value
})
</script>

<template>
  <div class="week-view">
    <!-- Полоска выбора дня в режиме "День" -->
    <div v-if="mode === 'daily'" class="day-selector" role="tablist" aria-label="Выбор дня недели">
      <button
        v-for="day in normalizedDays"
        :key="day.shortName"
        type="button"
        role="tab"
        class="day-tab"
        :class="{
          active: day.shortName === selectedDay,
          empty: day.subjects.length === 0,
        }"
        :aria-selected="day.shortName === selectedDay"
        @click="emit('select-day', day.shortName)"
      >
        <span class="day-name">{{ day.shortName }}</span>
        <span v-if="day.subjects.length > 0" class="day-badge">{{ day.subjects.length }}</span>
      </button>
    </div>

    <Day
      v-for="day in visibleDays"
      :key="day.shortName"
      :day="day"
    />
  </div>
</template>

<style lang="scss" scoped>
@use 'Week.scss';
</style>