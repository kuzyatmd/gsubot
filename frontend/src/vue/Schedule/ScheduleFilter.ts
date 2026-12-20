export type WeekType = 'top' | 'bottom'
export type ViewMode = 'daily' | 'weekly'

export class ScheduleFilter {
  course: number;
  group: string;
  subgroup: string;
  week: WeekType;

  constructor(
    course: number,
    group: string,
    subgroup: string,
    week: WeekType
  ) {
    this.course   = course;
    this.group    = group;
    this.subgroup = subgroup;
    this.week     = week;
  }
}

