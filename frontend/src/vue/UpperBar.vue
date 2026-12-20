<!-- @/vue/UpperBar.vue -->
<script setup lang="ts">
import ScheduleIcon from '@/svg/graduation-cap.svg'
import UserIcon from '@/svg/user.svg'
import InfoIcon from '@/svg/info.svg'
import ThemeButton from '@/vue/UpperBar/ThemeButton.vue'
import { useNavigationStore } from '@/ts/navigation'

const nav = useNavigationStore()
</script>

<template>
  <div id="upperbar">
    <!-- Левая часть: иконки разделов -->
    <div class="bar-left">
      <button
        type="button"
        class="nav-icon-btn"
        :class="{ active: nav.activePage === 'schedule' }"
        aria-label="Расписание"
        title="Расписание"
        @click="nav.setPage('schedule')"
      >
        <ScheduleIcon />
      </button>

      <button
        type="button"
        class="nav-icon-btn"
        :class="{ active: nav.activePage === 'settings' }"
        aria-label="Настройки пользователя"
        title="Настройки пользователя"
        @click="nav.setPage('settings')"
      >
        <UserIcon />
      </button>
    </div>

    <!-- Правая часть: информация и смена темы -->
    <div class="bar-right">
      <button
        type="button"
        class="nav-icon-btn"
        :class="{ active: nav.activePage === 'info' }"
        aria-label="Информация"
        title="Информация"
        @click="nav.setPage('info')"
      >
        <InfoIcon />
      </button>

      <ThemeButton />
    </div>
  </div>
</template>

<style lang="scss">
@use '@/css/UpperBar.scss';
</style>