<!-- @/vue/Pages/UserSettings.vue -->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import UsersIcon from '@/svg/user.svg'
import CourseIcon from '@/svg/graduation-cap.svg'
import { useUserSettingsStore, type SubgroupOption } from '@/ts/storage/userSettings'

const settings = useUserSettingsStore()
const isExpanded = ref(true)

const subgroupOptions: { value: SubgroupOption; label: string; short: string }[] = [
  { value: '1', label: '1 подгруппа', short: '1 п/г' },
  { value: '2', label: '2 подгруппа', short: '2 п/г' },
  { value: 'all', label: 'Вся группа', short: 'вся гр.' },
]

const shortSubgroupLabel = computed(
  () => subgroupOptions.find((o) => o.value === settings.subgroup)?.short ?? ''
)

onMounted(() => {
  settings.loadFaculties()
})
</script>

<template>
  <div class="user-settings-page">
    <header class="settings-page-header">
      <h2>Настройки профиля</h2>
    </header>

    <section class="group-selector-card">
      <!-- Шапка карточки с текущей сводкой -->
      <header class="card-header" @click="isExpanded = !isExpanded">
        <div class="header-left">
          <UsersIcon class="header-icon" />
          <h3>Выбор группы</h3>
        </div>

        <div class="header-right">
          <div class="summary-badge">
            <strong>{{ settings.group || 'Не выбрана' }}</strong>
            <template v-if="settings.group">
              · {{ settings.course }} курс · {{ shortSubgroupLabel }}
            </template>
          </div>

          <svg
            class="chevron-icon"
            :class="{ collapsed: !isExpanded }"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <polyline points="18 15 12 9 6 15" />
          </svg>
        </div>
      </header>

      <!-- Тело настроек -->
      <div v-show="isExpanded" class="card-body">
        <!-- Факультет -->
        <div class="filter-row">
          <div class="row-label">
            <svg class="row-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <path d="M3 21h18M5 21V7l7-4 7 4v14M9 21v-6h6v6" />
            </svg>
            <span>Факультет</span>
          </div>

          <div class="tabs-group">
            <button
              v-for="fac in settings.faculties"
              :key="fac.slug"
              type="button"
              class="tab-btn"
              :class="{ active: settings.facultySlug === fac.slug }"
              :title="fac.name"
              @click="settings.setFaculty(fac.slug)"
            >
              {{ fac.short_name || fac.name }}
            </button>
          </div>
        </div>

        <!-- Курс -->
        <div class="filter-row">
          <div class="row-label">
            <CourseIcon class="row-icon" />
            <span>Курс</span>
          </div>

          <div class="tabs-group">
            <button
              v-for="c in settings.availableCourses"
              :key="c"
              type="button"
              class="tab-btn"
              :class="{ active: settings.course === c }"
              @click="settings.setCourse(c)"
            >
              {{ c }} курс
            </button>
          </div>
        </div>

        <!-- Группа -->
        <div class="filter-row">
          <div class="row-label">
            <UsersIcon class="row-icon" />
            <span>Группа</span>
          </div>

          <div class="chips-group">
            <button
              v-for="grp in settings.availableGroups"
              :key="grp"
              type="button"
              class="chip-btn"
              :class="{ active: settings.group === grp }"
              @click="settings.setGroup(grp)"
            >
              {{ grp }}
            </button>
          </div>
        </div>

        <!-- Подгруппа -->
        <div class="filter-row">
          <div class="row-label">
            <svg class="row-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="4" width="18" height="16" rx="2" />
              <line x1="12" y1="4" x2="12" y2="20" />
            </svg>
            <span>Подгруппа</span>
          </div>

          <div class="segmented-control">
            <button
              v-for="opt in subgroupOptions"
              :key="opt.value"
              type="button"
              class="seg-btn"
              :class="{ active: settings.subgroup === opt.value }"
              @click="settings.setSubgroup(opt.value)"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>

        <!-- Неделя -->
        <div class="filter-row">
          <div class="row-label">
            <svg class="row-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="4" width="18" height="18" rx="2" />
              <line x1="16" y1="2" x2="16" y2="6" />
              <line x1="8" y1="2" x2="8" y2="6" />
              <line x1="3" y1="10" x2="21" y2="10" />
            </svg>
            <span>Неделя</span>
          </div>

          <div class="week-control">
            <button
              type="button"
              class="week-btn"
              :class="{ 'active-top': settings.week === 'top' }"
              @click="settings.setWeek('top')"
            >
              <span class="dot blue"></span>
              <span>Над чертой</span>
            </button>

            <button
              type="button"
              class="week-btn"
              :class="{ 'active-bottom': settings.week === 'bottom' }"
              @click="settings.setWeek('bottom')"
            >
              <span class="dot red"></span>
              <span>Под чертой</span>
            </button>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<style lang="scss" scoped>
@use 'UserSettings.scss';
</style>