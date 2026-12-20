export class Subject {
  num: number
  time: string
  room: string
  subject: string
  teacher: string
  type?: string
  canceled?: boolean
  cancelReason?: string
  overrideReason?: string

  constructor(
    num: number,
    time: string,
    room: string,
    subject: string,
    teacher: string,
    options?: {
      type?: string
      canceled?: boolean
      cancelReason?: string
      overrideReason?: string
    }
  ) {
    this.num = num
    this.time = time
    this.room = room
    this.subject = subject
    this.teacher = teacher
    this.type = options?.type
    this.canceled = options?.canceled ?? false
    this.cancelReason = options?.cancelReason
    this.overrideReason = options?.overrideReason
  }
}
