import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import { ScheduleFilter, type WeekType } from '@/vue/Schedule/ScheduleFilter'
import { appCache } from '@/ts/storage/localCache'
import { fetchFaculties, fetchGroups, type FacultyDTO } from '@/ts/api/schedule'

export type SubgroupOption = '1' | '2' | 'all'

interface SavedSettings {
  facultySlug: string
  course: number
  group: string
  subgroup: SubgroupOption
  week: WeekType
}

const SETTINGS_CACHE_KEY = 'user_settings'
const FACULTIES_CACHE_KEY = 'faculties_list'
const DICT_TTL_MS = 60 * 60 * 1000 // 1 час кэша для справочников

export const useUserSettingsStore = defineStore('userSettings', () => {
  // 1. Восстанавливаем настройки пользователя из LocalCache
  const saved = appCache.get<SavedSettings>(SETTINGS_CACHE_KEY)

  const facultySlug = ref<string>(saved?.facultySlug ?? '')
  const course = ref<number>(saved?.course ?? 1)
  const group = ref<string>(saved?.group ?? '')
  const subgroup = ref<SubgroupOption>(saved?.subgroup ?? '1')
  const week = ref<WeekType>(saved?.week ?? 'top')

  // 2. Справочники с кэшированием
  const faculties = ref<FacultyDTO[]>(appCache.get<FacultyDTO[]>(FACULTIES_CACHE_KEY) ?? [])
  const initialGroupsKey =
    facultySlug.value && course.value ? `groups:${facultySlug.value}:${course.value}` : ''
  const availableGroups = ref<string[]>(
    initialGroupsKey ? (appCache.get<string[]>(initialGroupsKey) ?? []) : []
  )
  const isLoadingMeta = ref(false)

  const currentFaculty = computed(
    () => faculties.value.find((f) => f.slug === facultySlug.value) ?? faculties.value[0]
  )

  const availableCourses = computed(() => currentFaculty.value?.courses ?? [])

  const filter = computed(
    () => new ScheduleFilter(course.value, group.value, subgroup.value, week.value)
  )

  // Загрузка списка факультетов (из кэша или API)
  async function loadFaculties() {
    if (faculties.value.length === 0) {
      isLoadingMeta.value = true
    }
    try {
      const fresh = await fetchFaculties()
      faculties.value = fresh
      appCache.set(FACULTIES_CACHE_KEY, fresh, DICT_TTL_MS)

      if (!facultySlug.value || !fresh.some((f) => f.slug === facultySlug.value)) {
        facultySlug.value = fresh[0]?.slug ?? ''
      }
      await loadGroupsForCurrentSelection()
    } finally {
      isLoadingMeta.value = false
    }
  }

  // Загрузка списка групп для выбранного факультета и курса (с кэшем по ключу)
  async function loadGroupsForCurrentSelection() {
    if (!facultySlug.value) return

    const cacheKey = `groups:${facultySlug.value}:${course.value}`
    const cachedGroups = appCache.get<string[]>(cacheKey)
    if (cachedGroups) {
      availableGroups.value = cachedGroups
    }

    try {
      const freshGroups = await fetchGroups(facultySlug.value, course.value)
      availableGroups.value = freshGroups
      appCache.set(cacheKey, freshGroups, DICT_TTL_MS)

      if (!group.value || !freshGroups.includes(group.value)) {
        group.value = freshGroups[0] ?? ''
      }
    } catch {
      // Если бэкенд временно недоступен, остаёмся на данных из кэша
    }
  }

  async function setFaculty(slug: string) {
    facultySlug.value = slug
    const courses = availableCourses.value
    if (!courses.includes(course.value)) {
      course.value = courses[0] ?? 1
    }
    await loadGroupsForCurrentSelection()
  }

  async function setCourse(newCourse: number) {
    course.value = newCourse
    await loadGroupsForCurrentSelection()
  }

  function setGroup(newGroup: string) {
    group.value = newGroup
  }

  function setSubgroup(newSubgroup: SubgroupOption) {
    subgroup.value = newSubgroup
  }

  function setWeek(newWeek: WeekType) {
    week.value = newWeek
  }

  // Автосохранение выбранных настроек пользователя в LocalCache
  watch(
    [facultySlug, course, group, subgroup, week],
    () => {
      appCache.set<SavedSettings>(SETTINGS_CACHE_KEY, {
        facultySlug: facultySlug.value,
        course: course.value,
        group: group.value,
        subgroup: subgroup.value,
        week: week.value,
      })
    }
  )

  return {
    faculties,
    facultySlug,
    course,
    group,
    subgroup,
    week,
    currentFaculty,
    availableCourses,
    availableGroups,
    isLoadingMeta,
    filter,
    loadFaculties,
    setFaculty,
    setCourse,
    setGroup,
    setSubgroup,
    setWeek,
  }
})
