import { Subject } from '@/vue/Schedule/Subject'
import { Day } from '@/vue/Schedule/Day'
import { Week } from '@/vue/Schedule/Week'
import type { ScheduleFilter } from '@/vue/Schedule/ScheduleFilter'

export interface FacultyDTO {
  slug: string
  name: string
  short_name?: string
  courses: number[]
}

interface RawPairDTO {
  pair: number
  time: string
  week_type: string // "all" | "upper" | "lower"
  subgroup?: number
  subject: string
  type?: string
  teacher: string
  room: string
  canceled?: boolean
  cancel_reason?: string
  override_reason?: string
}

interface RawScheduleResponse {
  faculty: string
  faculty_slug: string
  course: number
  group: string
  updated_at: string
  days: Record<string, RawPairDTO[]>
}

const DAYS_ORDER: { key: string; shortName: string; fullName: string }[] = [
  { key: 'monday', shortName: 'Пн', fullName: 'Понедельник' },
  { key: 'tuesday', shortName: 'Вт', fullName: 'Вторник' },
  { key: 'wednesday', shortName: 'Ср', fullName: 'Среда' },
  { key: 'thursday', shortName: 'Чт', fullName: 'Четверг' },
  { key: 'friday', shortName: 'Пт', fullName: 'Пятница' },
  { key: 'saturday', shortName: 'Сб', fullName: 'Суббота' },
]

export async function fetchFaculties(signal?: AbortSignal): Promise<FacultyDTO[]> {
  const res = await fetch('/api/v1/faculties', { signal })
  if (!res.ok) throw new Error(`Ошибка загрузки факультетов: ${res.status}`)
  return await res.json()
}

export async function fetchGroups(
  facultySlug: string,
  course: number,
  signal?: AbortSignal
): Promise<string[]> {
  const params = new URLSearchParams({
    faculty: facultySlug,
    course: String(course),
  })
  const res = await fetch(`/api/v1/groups?${params.toString()}`, { signal })
  if (!res.ok) throw new Error(`Ошибка загрузки групп: ${res.status}`)
  return await res.json()
}

export async function fetchScheduleWeek(
  facultySlug: string,
  filter: ScheduleFilter,
  signal?: AbortSignal
): Promise<{ week: Week; updatedAt: string }> {
  const params = new URLSearchParams({
    faculty: facultySlug,
    group: filter.group,
  })

  const res = await fetch(`/api/v1/schedule?${params.toString()}`, { signal })
  if (!res.ok) {
    if (res.status === 404) throw new Error(`Расписание для группы ${filter.group} не найдено`)
    throw new Error(`Ошибка загрузки расписания: ${res.status}`)
  }

  const data: RawScheduleResponse = await res.json()
  const rawDays = data.days ?? {}
  const targetWeek = filter.week === 'top' ? 'upper' : 'lower'

  const days = DAYS_ORDER.map(({ key, shortName, fullName }) => {
    const pairs = rawDays[key] ?? []

    const filteredPairs = pairs.filter((p) => {
      const weekMatches = p.week_type === 'all' || p.week_type === targetWeek
      const subgroupMatches =
        filter.subgroup === 'all' ||
        !p.subgroup ||
        p.subgroup === 0 ||
        String(p.subgroup) === filter.subgroup

      return weekMatches && subgroupMatches
    })

    const subjects = filteredPairs.map(
      (p) =>
        new Subject(p.pair, p.time, p.room, p.subject, p.teacher, {
          type: p.type,
          canceled: p.canceled,
          cancelReason: p.cancel_reason,
          overrideReason: p.override_reason,
        })
    )

    return new Day(shortName, fullName, subjects)
  })

  return {
    week: new Week(days),
    updatedAt: data.updated_at ?? '',
  }
}