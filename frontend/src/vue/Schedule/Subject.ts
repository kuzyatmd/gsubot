export class Subject {
  num: number;
  time: string;
  room: string;
  subject: string;
  teacher: string;
  
  constructor(
    num: number,
    time: string,
    room: string,
    subject: string,
    teacher: string,
  ) {
    this.num = num; 
    this.time = time; 
    this.room = room; 
    this.subject = subject; 
    this.teacher = teacher; 
  }
}
