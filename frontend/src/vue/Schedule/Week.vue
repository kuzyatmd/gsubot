<script setup lang="ts">
import { computed } from 'vue'
import type { Week as WeekModel } from '@/vue/Schedule/Week'
import type { ViewMode } from '@/vue/Schedule/ScheduleFilter'
import Day from '@/vue/Schedule/Day.vue'

const props = withDefaults(
  defineProps<{
    week: WeekModel
    mode?: ViewMode
  }>(),
  {
    mode: 'weekly',
  }
)

const visibleDays = computed(() => {
  if (props.mode === 'daily') {
    return props.week.days.slice(0, 1)
  }
  return props.week.days
})
</script>

<template>
  <div class="week-view">
    <div v-if="visibleDays.length === 0" class="empty-week">
      Расписание на неделю отсутствует
    </div>

    <Day
      v-else
      v-for="day in visibleDays"
      :key="day.shortName"
      :day="day"
    />
  </div>
</template>

<style lang="scss" scoped>
@use 'Week.scss';
</style>
