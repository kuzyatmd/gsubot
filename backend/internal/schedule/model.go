package schedule

import "strings"

const (
	WeekAll   = "all"
	WeekUpper = "upper"
	WeekLower = "lower"

	ActionReplace = "replace"
	ActionCancel  = "cancel"
	ActionAdd     = "add"

	ChangeAdded   = "added"
	ChangeRemoved = "removed"
	ChangeChanged = "changed"
)

var ValidDays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

var PairTimes = map[int]string{
	1: "09:00-10:35",
	2: "10:45-12:20",
	3: "12:40-14:15",
	4: "14:35-16:10",
	5: "16:30-18:05",
	6: "18:15-19:50",
	7: "20:00-21:35",
}

// Lesson is a single class in a group's weekly timetable.
type Lesson struct {
	Pair         int    `yaml:"pair" json:"pair"`
	Time         string `yaml:"time" json:"time"`
	WeekType     string `yaml:"week_type" json:"week_type"`
	Subgroup     int    `yaml:"subgroup" json:"subgroup"`
	Subject      string `yaml:"subject" json:"subject"`
	Type         string `yaml:"type" json:"type"`
	Teacher      string `yaml:"teacher" json:"teacher"`
	Room         string `yaml:"room" json:"room"`
	Canceled     bool   `yaml:"canceled,omitempty" json:"canceled,omitempty"`
	CancelReason string `yaml:"cancel_reason,omitempty" json:"cancel_reason,omitempty"`
}

// LessonPatch holds optional replacement fields from overrides.yaml.
type LessonPatch struct {
	Time     *string `yaml:"time,omitempty" json:"time,omitempty"`
	WeekType *string `yaml:"week_type,omitempty" json:"week_type,omitempty"`
	Subgroup *int    `yaml:"subgroup,omitempty" json:"subgroup,omitempty"`
	Subject  *string `yaml:"subject,omitempty" json:"subject,omitempty"`
	Type     *string `yaml:"type,omitempty" json:"type,omitempty"`
	Teacher  *string `yaml:"teacher,omitempty" json:"teacher,omitempty"`
	Room     *string `yaml:"room,omitempty" json:"room,omitempty"`
	Pair     *int    `yaml:"pair,omitempty" json:"pair,omitempty"`
}

// Master is the unified timetable of every faculty (storage/raw/master.yaml).
type Master struct {
	Semester  string    `yaml:"semester" json:"semester"`
	UpdatedAt string    `yaml:"updated_at" json:"updated_at"`
	Faculties []Faculty `yaml:"faculties" json:"faculties"`
}

// Faculty is one faculty in the master tree.
type Faculty struct {
	Slug      string  `yaml:"slug" json:"slug"`
	Name      string  `yaml:"name" json:"name"`
	ShortName string  `yaml:"short_name" json:"short_name"`
	Groups    []Group `yaml:"groups" json:"groups"`
}

// Group is one student group in the master tree.
type Group struct {
	Course int                 `yaml:"course" json:"course"`
	Name   string              `yaml:"name" json:"name"`
	Days   map[string][]Lesson `yaml:"days" json:"days"`
}

// OverridesFile is storage/raw/overrides.yaml.
type OverridesFile struct {
	Overrides []Override `yaml:"overrides" json:"overrides"`
}

// Override is a point change applied on top of master.yaml.
type Override struct {
	Faculty  string      `yaml:"faculty" json:"faculty"`
	Group    string      `yaml:"group" json:"group"`
	Day      string      `yaml:"day" json:"day"`
	Pair     int         `yaml:"pair" json:"pair"`
	WeekType string      `yaml:"week_type,omitempty" json:"week_type,omitempty"`
	Subgroup *int        `yaml:"subgroup,omitempty" json:"subgroup,omitempty"`
	Action   string      `yaml:"action" json:"action"`
	Reason   string      `yaml:"reason,omitempty" json:"reason,omitempty"`
	Data     LessonPatch `yaml:"data,omitempty" json:"data,omitempty"`
}

// GroupSchedule is the split-file / API representation of one group.
type GroupSchedule struct {
	Faculty     string `yaml:"faculty" json:"faculty"`
	FacultySlug string `yaml:"faculty_slug" json:"faculty_slug"`
	Course      int    `yaml:"course" json:"course"`
	Group       string `yaml:"group" json:"group"`
	Semester    string `yaml:"semester,omitempty" json:"semester,omitempty"`
	UpdatedAt   string `yaml:"updated_at" json:"updated_at"`
	Days        Days   `yaml:"days" json:"days"`
}

// Days holds lessons grouped by weekday key (monday..sunday).
type Days struct {
	Monday    []Lesson `yaml:"monday,omitempty" json:"monday,omitempty"`
	Tuesday   []Lesson `yaml:"tuesday,omitempty" json:"tuesday,omitempty"`
	Wednesday []Lesson `yaml:"wednesday,omitempty" json:"wednesday,omitempty"`
	Thursday  []Lesson `yaml:"thursday,omitempty" json:"thursday,omitempty"`
	Friday    []Lesson `yaml:"friday,omitempty" json:"friday,omitempty"`
	Saturday  []Lesson `yaml:"saturday,omitempty" json:"saturday,omitempty"`
	Sunday    []Lesson `yaml:"sunday,omitempty" json:"sunday,omitempty"`
}

func (d *Days) Set(day string, lessons []Lesson) {
	switch day {
	case "monday":
		d.Monday = lessons
	case "tuesday":
		d.Tuesday = lessons
	case "wednesday":
		d.Wednesday = lessons
	case "thursday":
		d.Thursday = lessons
	case "friday":
		d.Friday = lessons
	case "saturday":
		d.Saturday = lessons
	case "sunday":
		d.Sunday = lessons
	}
}

func (d Days) Get(day string) []Lesson {
	switch day {
	case "monday":
		return d.Monday
	case "tuesday":
		return d.Tuesday
	case "wednesday":
		return d.Wednesday
	case "thursday":
		return d.Thursday
	case "friday":
		return d.Friday
	case "saturday":
		return d.Saturday
	case "sunday":
		return d.Sunday
	default:
		return nil
	}
}

func DaysFromMap(in map[string][]Lesson) Days {
	var d Days
	for _, day := range ValidDays {
		if lessons := in[day]; len(lessons) > 0 {
			d.Set(day, lessons)
		}
	}
	return d
}

func (d Days) Map() map[string][]Lesson {
	out := map[string][]Lesson{}
	for _, day := range ValidDays {
		if lessons := d.Get(day); len(lessons) > 0 {
			out[day] = lessons
		}
	}
	return out
}

// FacultyIndex is one faculty entry in the UI index.
type FacultyIndex struct {
	Slug    string `yaml:"slug" json:"slug"`
	Name    string `yaml:"name" json:"name"`
	Full    string `yaml:"full_name,omitempty" json:"full_name,omitempty"`
	Courses []int  `yaml:"courses" json:"courses"`
}

// GroupIndex is one group entry in the storage index.
type GroupIndex struct {
	Name   string `yaml:"name" json:"name"`
	Slug   string `yaml:"slug" json:"slug"`
	Course int    `yaml:"course" json:"course"`
}

// Index is written to storage/schedules/index.yaml.
type Index struct {
	UpdatedAt string                  `yaml:"updated_at" json:"updated_at"`
	Faculties []FacultyIndex          `yaml:"faculties" json:"faculties"`
	Groups    map[string][]GroupIndex `yaml:"groups" json:"groups"`
}

// FacultyAPI is the public /api/v1/faculties item.
type FacultyAPI struct {
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Courses []int  `json:"courses"`
}

// Snapshot is storage/state/last_snapshot.yaml used by the diff engine.
type Snapshot struct {
	Semester  string         `yaml:"semester" json:"semester"`
	UpdatedAt string         `yaml:"updated_at" json:"updated_at"`
	Lessons   []SnapshotItem `yaml:"lessons" json:"lessons"`
}

// SnapshotItem is one lesson keyed for diffing.
type SnapshotItem struct {
	Faculty string `yaml:"faculty" json:"faculty"`
	Group   string `yaml:"group" json:"group"`
	Day     string `yaml:"day" json:"day"`
	Lesson  `yaml:",inline"`
}

// LessonKey uniquely identifies a lesson slot.
type LessonKey struct {
	Faculty  string `json:"faculty" yaml:"faculty"`
	Group    string `json:"group" yaml:"group"`
	Day      string `json:"day" yaml:"day"`
	Pair     int    `json:"pair" yaml:"pair"`
	WeekType string `json:"week_type" yaml:"week_type"`
	Subgroup int    `json:"subgroup" yaml:"subgroup"`
}

func (k LessonKey) String() string {
	return strings.Join([]string{
		k.Faculty, k.Group, k.Day,
		itoa(k.Pair), k.WeekType, itoa(k.Subgroup),
	}, "|")
}

func KeyOf(faculty, group, day string, l Lesson) LessonKey {
	week := l.WeekType
	if week == "" {
		week = WeekAll
	}
	return LessonKey{
		Faculty:  faculty,
		Group:    group,
		Day:      day,
		Pair:     l.Pair,
		WeekType: week,
		Subgroup: l.Subgroup,
	}
}

// FieldChange is one modified field inside a changed lesson.
type FieldChange struct {
	Field    string `json:"field" yaml:"field"`
	OldValue string `json:"old_value" yaml:"old_value"`
	NewValue string `json:"new_value" yaml:"new_value"`
}

// ChangeEvent is a diff event for the notification bus.
type ChangeEvent struct {
	Kind   string        `json:"kind" yaml:"kind"`
	Key    LessonKey     `json:"key" yaml:"key"`
	Old    *Lesson       `json:"old,omitempty" yaml:"old,omitempty"`
	New    *Lesson       `json:"new,omitempty" yaml:"new,omitempty"`
	Fields []FieldChange `json:"fields,omitempty" yaml:"fields,omitempty"`
	Reason string        `json:"reason,omitempty" yaml:"reason,omitempty"`
}

// ValidationError describes a master/overrides problem with location.
type ValidationError struct {
	File    string `json:"file"`
	Line    int    `json:"line,omitempty"`
	Faculty string `json:"faculty,omitempty"`
	Group   string `json:"group,omitempty"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	var b strings.Builder
	if e.File != "" {
		b.WriteString(e.File)
	}
	if e.Line > 0 {
		if b.Len() > 0 {
			b.WriteByte(':')
		}
		b.WriteString(itoa(e.Line))
	}
	if e.Faculty != "" {
		if b.Len() > 0 {
			b.WriteString(": ")
		}
		b.WriteString("faculty=")
		b.WriteString(e.Faculty)
	}
	if e.Group != "" {
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString("group=")
		b.WriteString(e.Group)
	}
	if b.Len() > 0 {
		b.WriteString(": ")
	}
	b.WriteString(e.Message)
	return b.String()
}

// ValidationErrors is a list of validation problems.
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return "validation failed"
	}
	parts := make([]string, len(e))
	for i, item := range e {
		parts[i] = item.Error()
	}
	return strings.Join(parts, "; ")
}

func IsValidDay(day string) bool {
	for _, d := range ValidDays {
		if d == day {
			return true
		}
	}
	return false
}

func IsValidWeekType(week string) bool {
	return week == WeekAll || week == WeekUpper || week == WeekLower
}

func IsValidPair(pair int) bool {
	return pair >= 1 && pair <= 7
}

func IsValidAction(action string) bool {
	return action == ActionReplace || action == ActionCancel || action == ActionAdd
}

func NormalizeLessonType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "лк", "лекция", "лекц", "lecture":
		return "лк"
	case "пр", "практика", "практ", "practice":
		return "пр"
	case "лб", "лабораторная", "лаб", "lab":
		return "лб"
	case "сем", "семинар", "seminar":
		return "сем"
	default:
		return strings.TrimSpace(t)
	}
}

func CloneMaster(in Master) Master {
	out := Master{
		Semester:  in.Semester,
		UpdatedAt: in.UpdatedAt,
		Faculties: make([]Faculty, len(in.Faculties)),
	}
	for i, f := range in.Faculties {
		cf := Faculty{
			Slug:      f.Slug,
			Name:      f.Name,
			ShortName: f.ShortName,
			Groups:    make([]Group, len(f.Groups)),
		}
		for j, g := range f.Groups {
			cg := Group{
				Course: g.Course,
				Name:   g.Name,
				Days:   map[string][]Lesson{},
			}
			for day, lessons := range g.Days {
				cp := make([]Lesson, len(lessons))
				copy(cp, lessons)
				cg.Days[day] = cp
			}
			cf.Groups[j] = cg
		}
		out.Faculties[i] = cf
	}
	return out
}

func CloneLesson(l Lesson) Lesson { return l }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
