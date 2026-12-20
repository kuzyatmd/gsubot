package schedule

// Lesson is a single class in a group's weekly timetable.
type Lesson struct {
	Pair     int    `yaml:"pair" json:"pair"`
	Time     string `yaml:"time" json:"time"`
	WeekType string `yaml:"week_type" json:"week_type"`
	Subject  string `yaml:"subject" json:"subject"`
	Type     string `yaml:"type" json:"type"`
	Teacher  string `yaml:"teacher" json:"teacher"`
	Room     string `yaml:"room" json:"room"`
	Subgroup int    `yaml:"subgroup,omitempty" json:"subgroup,omitempty"`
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

func (d *Days) append(day string, lesson Lesson) {
	switch day {
	case "monday":
		d.Monday = append(d.Monday, lesson)
	case "tuesday":
		d.Tuesday = append(d.Tuesday, lesson)
	case "wednesday":
		d.Wednesday = append(d.Wednesday, lesson)
	case "thursday":
		d.Thursday = append(d.Thursday, lesson)
	case "friday":
		d.Friday = append(d.Friday, lesson)
	case "saturday":
		d.Saturday = append(d.Saturday, lesson)
	case "sunday":
		d.Sunday = append(d.Sunday, lesson)
	}
}

func (d Days) empty() bool {
	return len(d.Monday)+len(d.Tuesday)+len(d.Wednesday)+len(d.Thursday)+
		len(d.Friday)+len(d.Saturday)+len(d.Sunday) == 0
}

// GroupSchedule is the normalized timetable stored as YAML and served as JSON.
type GroupSchedule struct {
	Faculty     string `yaml:"faculty" json:"faculty"`
	FacultySlug string `yaml:"faculty_slug" json:"faculty_slug"`
	Course      int    `yaml:"course" json:"course"`
	Group       string `yaml:"group" json:"group"`
	UpdatedAt   string `yaml:"updated_at" json:"updated_at"`
	Days        Days   `yaml:"days" json:"days"`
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
