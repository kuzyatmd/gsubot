import { Subject } from '@/vue/Schedule/Subject'
import { Day } from '@/vue/Schedule/Day'
import { Week } from '@/vue/Schedule/Week'

interface RawLessonDTO {
  pair_number: number
  room: string
  subgroup: number
  subject: string
  teacher: string
  time: string
  week: string
}

interface RawScheduleResponse {
  lessons: RawLessonDTO[]
}

function getTodayDayMeta(): { shortName: string; fullName: string } {
  const days = [
    { shortName: 'Вс', fullName: 'Воскресенье' },
    { shortName: 'Пн', fullName: 'Понедельник' },
    { shortName: 'Вт', fullName: 'Вторник' },
    { shortName: 'Ср', fullName: 'Среда' },
    { shortName: 'Чт', fullName: 'Четверг' },
    { shortName: 'Пт', fullName: 'Пятница' },
    { shortName: 'Сб', fullName: 'Суббота' },
  ]
  return days[new Date().getDay()]
}

export async function fetchScheduleWeek(signal?: AbortSignal): Promise<Week> {
  const response = await fetch('/api/schedule', {
    method: 'GET',
    headers: { Accept: 'application/json' },
    signal,
  })

  if (!response.ok) {
    throw new Error(`Ошибка загрузки расписания: ${response.status} ${response.statusText}`)
  }

  const data: RawScheduleResponse = await response.json()
  const rawLessons = Array.isArray(data.lessons) ? data.lessons : []

  const subjects = rawLessons.map(
    (item) =>
      new Subject(
        item.pair_number,
        item.time,
        item.room,
        item.subject,
        item.teacher
      )
  )

  const { shortName, fullName } = getTodayDayMeta()
  const today = new Day(shortName, fullName, subjects)

  return new Week([today])
}
