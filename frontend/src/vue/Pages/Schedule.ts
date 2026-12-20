import { onMounted, onUnmounted, ref } from 'vue'
import { fetchScheduleWeek } from '@/ts/api/schedule'
import { Week } from '@/vue/Schedule/Week'
import type { Day } from '@/vue/Schedule/Day'
import type { ViewMode } from '@/vue/Schedule/ScheduleFilter'

export function useSchedulePage() {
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

  async function loadSchedule() {
    abortController?.abort()
    abortController = new AbortController()

    isLoading.value = true
    error.value = null

    try {
      const loadedWeek = await fetchScheduleWeek(abortController.signal)
      weekData.value = loadedWeek

      if (
        loadedWeek.days.length > 0 &&
        !loadedWeek.days.some((d: Day) => d.shortName === selectedDayShort.value)
      ) {
        selectedDayShort.value = loadedWeek.days[0].shortName
      }
    } catch (err) {
      if ((err as Error).name !== 'AbortError') {
        error.value = err instanceof Error ? err.message : 'Не удалось загрузить расписание'
      }
    } finally {
      isLoading.value = false
    }
  }

  onMounted(loadSchedule)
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