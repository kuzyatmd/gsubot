// @ts/storage/userSettings.ts
import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import { ScheduleFilter, type WeekType } from '@/vue/Schedule/ScheduleFilter'

export type SubgroupOption = '1' | '2' | 'all'

export interface FacultyData {
  slug: string
  name: string
  courses: Record<number, string[]>
}

const STORAGE_KEY = 'gsubot_user_filter'

// Временные справочные данные факультетов и групп (потом можно подгружать с API)
const FACULTIES_MOCK: FacultyData[] = [
  {
    slug: 'fmtp',
    name: 'ФМиТП',
    courses: {
      1: ['ИТП-11', 'М-11', 'магИТП-1', 'ПИ-11', 'ПМ-11', 'ПРО-11', 'ЭК-11'],
      2: ['ИТП-21', 'М-21', 'ПИ-21', 'ПМ-21', 'ПРО-21', 'ЭК-21'],
      3: ['ИТП-31', 'М-31', 'ПИ-31', 'ПМ-31', 'ПРО-31'],
      4: ['ИТП-41', 'М-41', 'ПИ-41', 'ПМ-41'],
    },
  },
  {
    slug: 'fpi',
    name: 'ФПиИ',
    courses: {
      1: ['АС-11', 'ПО-11', 'ФИ-11'],
      2: ['АС-21', 'ПО-21', 'ФИ-21'],
      3: ['АС-31', 'ПО-31'],
      4: ['АС-41', 'ПО-41'],
    },
  },
  {
    slug: 'ef',
    name: 'Экономический',
    courses: {
      1: ['БУ-11', 'МН-11', 'ФК-11'],
      2: ['БУ-21', 'МН-21', 'ФК-21'],
      3: ['БУ-31', 'МН-31'],
      4: ['БУ-41', 'МН-41'],
    },
  },
]

export const useUserSettingsStore = defineStore('userSettings', () => {
  const faculties = ref<FacultyData[]>(FACULTIES_MOCK)

  const facultySlug = ref<string>('fmtp')
  const course = ref<number>(1)
  const group = ref<string>('ИТП-11')
  const subgroup = ref<SubgroupOption>('1')
  const week = ref<WeekType>('bottom')

  // Восстановление сохранённого выбора из localStorage
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved) {
    try {
      const parsed = JSON.parse(saved)
      if (parsed.facultySlug) facultySlug.value = parsed.facultySlug
      if (parsed.course) course.value = parsed.course
      if (parsed.group) group.value = parsed.group
      if (parsed.subgroup) subgroup.value = parsed.subgroup
      if (parsed.week) week.value = parsed.week
    } catch { }
  }

  const currentFaculty = computed(
    () => faculties.value.find((f) => f.slug === facultySlug.value) ?? faculties.value[0]
  )

  const availableCourses = computed(() =>
    Object.keys(currentFaculty.value.courses).map(Number)
  )

  const availableGroups = computed(
    () => currentFaculty.value.courses[course.value] ?? []
  )

  // Экземпляр вашего класса ScheduleFilter для передачи в запросы расписания
  const filter = computed(
    () => new ScheduleFilter(course.value, group.value, subgroup.value, week.value)
  )

  function setFaculty(slug: string) {
    facultySlug.value = slug
    const courses = availableCourses.value
    if (!courses.includes(course.value)) {
      course.value = courses[0] ?? 1
    }
    const groups = availableGroups.value
    if (!groups.includes(group.value)) {
      group.value = groups[0] ?? ''
    }
  }

  function setCourse(newCourse: number) {
    course.value = newCourse
    const groups = availableGroups.value
    if (!groups.includes(group.value)) {
      group.value = groups[0] ?? ''
    }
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

  // Автосохранение при любом изменении
  watch(
    [facultySlug, course, group, subgroup, week],
    () => {
      localStorage.setItem(
        STORAGE_KEY,
        JSON.stringify({
          facultySlug: facultySlug.value,
          course: course.value,
          group: group.value,
          subgroup: subgroup.value,
          week: week.value,
        })
      )
    },
    { deep: true }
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
    filter,
    setFaculty,
    setCourse,
    setGroup,
    setSubgroup,
    setWeek,
  }
})
