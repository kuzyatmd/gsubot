// src/ts/Schedule/Week.ts
import type { Day } from '@/vue/Schedule/Day';

export class Week {
  days: Day[];

  public constructor(days: Day[]) {
    this.days = days;
  }
}