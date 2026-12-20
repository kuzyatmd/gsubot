<script setup lang="ts">
import { computed } from 'vue'
import type { Subject as SubjectModel } from '@/vue/Schedule/Subject'

const props = defineProps<{
  subject: SubjectModel
}>()

const formattedRoom = computed(() => {
  const room = props.subject.room?.trim()
  if (!room) return ''
  return room.toLowerCase().startsWith('ауд.') ? room : `ауд. ${room}`
})
</script>

<template>
  <article
    class="subject-card"
    :class="{
      'is-canceled': subject.canceled,
      'is-override': !subject.canceled && subject.overrideReason,
    }"
  >
    <div class="subject-top">
      <div class="subject-time">
        <span class="pair-num">{{ subject.num }}</span>
        <span class="time-text">{{ subject.time }}</span>
        <span v-if="subject.type" class="type-badge">{{ subject.type }}</span>
      </div>

      <div class="subject-badges">
        <span v-if="subject.canceled" class="status-badge canceled">Отменено</span>
        <span v-else-if="subject.overrideReason" class="status-badge override">Замена</span>
        <span v-if="formattedRoom && !subject.canceled" class="room-badge">{{ formattedRoom }}</span>
      </div>
    </div>

    <h4 class="subject-title">{{ subject.subject }}</h4>

    <p v-if="subject.canceled && subject.cancelReason" class="reason-text">
      Причина: {{ subject.cancelReason }}
    </p>
    <p v-else-if="subject.overrideReason" class="reason-text">
      {{ subject.overrideReason }}
    </p>

    <div v-if="subject.teacher && !subject.canceled" class="subject-teacher">
      <svg class="teacher-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <circle cx="12" cy="8" r="4" />
        <path d="M5 20a7 7 0 0 1 14 0" />
      </svg>
      <span>{{ subject.teacher }}</span>
    </div>
  </article>
</template>

<style lang="scss" scoped>
@use 'Subject.scss';
</style>
