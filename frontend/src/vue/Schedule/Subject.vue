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
  <article class="subject-card">
    <div class="subject-top">
      <div class="subject-time">
        <span class="pair-num">{{ subject.num }}</span>
        <span class="time-text">{{ subject.time }}</span>
      </div>

      <span v-if="formattedRoom" class="room-badge">{{ formattedRoom }}</span>
    </div>

    <h4 class="subject-title">{{ subject.subject }}</h4>

    <div v-if="subject.teacher" class="subject-teacher">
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