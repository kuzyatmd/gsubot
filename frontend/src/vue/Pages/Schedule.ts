import { onMounted, onUnmounted, ref, watch } from 'vue'
import { fetchScheduleWeek } from '@/ts/api/schedule'
import { useUserSettingsStore } from '@/ts/storage/userSettings'
import { appCache } from '@/ts/storage/localCache'
import { Week } from '@/vue/Schedule/Week'
import { Day } from '@/vue/Schedule/Day'
import { Subject } from '@/vue/Schedule/Subject'
import type { ViewMode } from '@/vue/Schedule/ScheduleFilter'

const SCHEDULE_TTL_MS = 15 * 60 * 1000 // 15 минут кэша для расписания

// Восстановление экземпляров классов Week -> Day -> Subject из простого JSON после localStorage
function hydrateWeek(raw: Week | null): Week | null {
  if (!raw || !Array.isArray(raw.days)) return null
  const days = raw.days.map(
    (d) =>
      new Day(
        d.shortName,
        d.fullName,
        (d.subjects ?? []).map(
          (s) =>
            new Subject(s.num, s.time, s.room, s.subject, s.teacher, {
              type: s.type,
              canceled: s.canceled,
              cancelReason: s.cancelReason,
              overrideReason: s.overrideReason,
            })
        )
      )
  )
  return new Week(days)
}

export function useSchedulePage() {
  const settings = useUserSettingsStore()

  const weekData = ref<Week>(new Week([]))
  const viewMode = ref<ViewMode>('daily')
  const selectedDayShort = ref<string>('')
  const isLoading = ref(true)
  const error = ref<string | null>(null)

  let abortController: AbortController | null = null

  function setViewMode(mode: ViewMode) {
    viewMode.value = mode
  }

  function selectDay(shortName: string) {
    selectedDayShort.value = shortName
  }

  function applyLoadedWeek(loadedWeek: Week) {
    if (!loadedWeek || !Array.isArray(loadedWeek.days)) return
    weekData.value = loadedWeek

    weekData.value = loadedWeek
    if (
      loadedWeek.days.length > 0 &&
      !loadedWeek.days.some((d: Day) => d.shortName === selectedDayShort.value)
    ) {
      // По умолчанию выбираем текущий день недели, если он есть в расписании, иначе первый
      const todayShort = ['Вс', 'Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб'][new Date().getDay()]
      const hasToday = loadedWeek.days.some((d: Day) => d.shortName === todayShort)
      selectedDayShort.value = hasToday ? todayShort : loadedWeek.days[0].shortName
    }
  }

  async function loadSchedule(forceRefresh = false) {
    abortController?.abort()
    abortController = new AbortController()

    error.value = null

    // 1. Если факультет или группа ещё не выбраны, сначала подгружаем справочники
    if (!settings.facultySlug || !settings.group) {
      isLoading.value = true
      try {
        await settings.loadFaculties()
      } catch (err) {
        error.value = err instanceof Error ? err.message : 'Не удалось загрузить список факультетов'
        isLoading.value = false
        return
      }
    }

    if (!settings.facultySlug || !settings.group) {
      isLoading.value = false
      return
    }

    // 2. Ключ кэша зависит от всех параметров фильтра
    const cacheKey = `schedule:${settings.facultySlug}:${settings.group}:${settings.subgroup}:${settings.week}`
    const cached = hydrateWeek(appCache.get<Week>(cacheKey))

    // Показываем данные из кэша мгновенно, без мигания лоадера
    if (cached && !forceRefresh) {
      applyLoadedWeek(cached)
      isLoading.value = false
    } else {
      isLoading.value = true
    }

    // 3. Запрашиваем свежие данные с бэкенда
    try {
      const { week: freshWeek } = await fetchScheduleWeek(
        settings.facultySlug,
        settings.filter,
        abortController.signal
      )
      appCache.set(cacheKey, fresh.week, SCHEDULE_TTL_MS)
      applyLoadedWeek(fresh.week)
    } catch (err) {
      if ((err as Error).name !== 'AbortError') {
        // Показываем ошибку только если в кэше вообще ничего не было
        if (!cached || forceRefresh) {
          error.value = err instanceof Error ? err.message : 'Не удалось загрузить расписание'
        }
      }
    } finally {
      isLoading.value = false
    }
  }

  // Автоматически обновляем расписание при изменении настроек (группы, подгруппы, недели)
  watch(
    () => [settings.facultySlug, settings.group, settings.subgroup, settings.week],
    () => {
      loadSchedule(false)
    }
  )

  onMounted(() => loadSchedule(false))
  onUnmounted(() => abortController?.abort())

  return {
    weekData,
    viewMode,
    selectedDayShort,
    isLoading,
    error,
    setViewMode,
    selectDay,
    loadSchedule,
  }
}