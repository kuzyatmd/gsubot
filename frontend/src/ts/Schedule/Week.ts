// src/ts/Schedule/Week.ts
import type { Day } from '@/ts/Schedule/Day';

export class Week {
  days: Day[];
  
  public constructor(days: Day[]) {
    this.days = days;
  }
}