<script setup lang="ts">
import { computed } from 'vue'
import RefreshIcon from '@/svg/refresh-cw.svg'
import { useSchedulePage } from '@/vue/Pages/Schedule'
import { useUserSettingsStore } from '@/ts/storage/userSettings'
import { useNavigationStore } from '@/ts/navigation'
import Week from '@/vue/Schedule/Week.vue'

const settings = useUserSettingsStore()
const nav = useNavigationStore()

const {
  weekData,
  viewMode,
  selectedDayShort,
  isLoading,
  error,
  setViewMode,
  selectDay,
  loadSchedule,
} = useSchedulePage()

const subgroupShort = computed(() => {
  if (settings.subgroup === '1') return '1 п/г'
  if (settings.subgroup === '2') return '2 п/г'
  return 'вся гр.'
})
</script>

<template>
  <div class="schedule-page">
    <header class="schedule-header">
      <div class="schedule-title-group">
        <h2>Расписание</h2>

        <button
          v-if="settings.group"
          type="button"
          class="profile-pill"
          title="Перейти к настройкам профиля"
          @click="nav.setPage('settings')"
        >
          <strong>{{ settings.group }}</strong> · {{ settings.course }} курс · {{ subgroupShort }}
        </button>
      </div>

      <div class="schedule-controls">
        <!-- Переключатель День / Неделя -->
        <div class="view-switcher" role="group" aria-label="Режим отображения">
          <button
            type="button"
            class="switch-btn"
            :class="{ active: viewMode === 'daily' }"
            @click="setViewMode('daily')"
          >
            День
          </button>
          <button
            type="button"
            class="switch-btn"
            :class="{ active: viewMode === 'weekly' }"
            @click="setViewMode('weekly')"
          >
            Неделя
          </button>
        </div>

        <button
          type="button"
          class="refresh-btn"
          :class="{ spinning: isLoading }"
          :disabled="isLoading"
          aria-label="Обновить расписание"
          title="Обновить"
          @click="loadSchedule(true)"
        >
          <RefreshIcon />
        </button>
      </div>
    </header>

    <div v-if="isLoading" class="state-box">Загрузка расписания...</div>

    <div v-else-if="error" class="state-box error">
      <p>{{ error }}</p>
      <button type="button" class="refresh-btn" aria-label="Повторить" @click="loadSchedule(true)">
        <RefreshIcon />
      </button>
    </div>

    <Week
      v-else
      :week="weekData"
      :mode="viewMode"
      :selected-day="selectedDayShort"
      @select-day="selectDay"
    />
  </div>
</template>

<style lang="scss" scoped>
@use 'Schedule.scss';
</style>