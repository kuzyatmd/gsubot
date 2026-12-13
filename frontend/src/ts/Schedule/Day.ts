import { Subject } from '@/ts/Schedule/Subject' 

export class Day {
  shortName: string;
  fullName: string;
  subjects: Subject[];
  
  constructor(
    shortName: string,
    fullName: string,
    subjects: Subject[]
  ) {
    this.shortName = shortName;
    this.fullName = fullName;
    this.subjects = subjects;
  }
}
