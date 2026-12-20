<script setup lang="ts">
import type { Day as DayModel } from '@/vue/Schedule/Day'
import Subject from '@/vue/Schedule/Subject.vue'

defineProps<{
  day: DayModel
}>()
</script>

<template>
  <section class="day-section">
    <header class="day-header">
      <h3 class="day-title">{{ day.fullName }}</h3>
      <span class="day-count">{{ day.subjects.length }} пар(ы)</span>
    </header>

    <div v-if="day.subjects.length === 0" class="empty-day">
      Пар нет
    </div>

    <div v-else class="subjects-list">
      <Subject
        v-for="subj in day.subjects"
        :key="`${day.shortName}-${subj.num}-${subj.subject}`"
        :subject="subj"
      />
    </div>
  </section>
</template>

<style lang="scss" scoped>
@use 'Day.scss';
</style>