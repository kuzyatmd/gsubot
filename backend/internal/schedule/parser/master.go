package parser

import (
	"fmt"
	"log/slog"
	"os"
	"sort"
	"time"

	"gsubot/internal/schedule"
	"gsubot/internal/schedule/repo"
)

// GroupsToMaster converts parsed group schedules into the unified master tree.
func GroupsToMaster(groups []schedule.GroupSchedule, semester string, now time.Time) schedule.Master {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if semester == "" {
		semester = defaultSemester(now)
	}
	bySlug := map[string]*schedule.Faculty{}
	order := []string{}
	for _, item := range groups {
		slug := item.FacultySlug
		if slug == "" {
			slug = schedule.Slug(item.Faculty)
		}
		fac, ok := bySlug[slug]
		if !ok {
			info := schedule.LookupFaculty(item.Faculty, slug)
			fac = &schedule.Faculty{
				Slug:      slug,
				Name:      item.Faculty,
				ShortName: info.Short,
			}
			if fac.Name == "" {
				fac.Name = info.Full
			}
			if fac.ShortName == "" {
				fac.ShortName = fac.Name
			}
			bySlug[slug] = fac
			order = append(order, slug)
		}
		days := item.Days.Map()
		for day, lessons := range days {
			for i := range lessons {
				if lessons[i].WeekType == "" {
					lessons[i].WeekType = schedule.WeekAll
				}
				lessons[i].Type = schedule.NormalizeLessonType(lessons[i].Type)
			}
			days[day] = lessons
		}
		fac.Groups = append(fac.Groups, schedule.Group{
			Course: item.Course,
			Name:   item.Group,
			Days:   days,
		})
	}
	sort.Strings(order)
	master := schedule.Master{
		Semester:  semester,
		UpdatedAt: now.UTC().Format(time.RFC3339),
	}
	for _, slug := range order {
		fac := bySlug[slug]
		sort.Slice(fac.Groups, func(i, j int) bool {
			if fac.Groups[i].Course != fac.Groups[j].Course {
				return fac.Groups[i].Course < fac.Groups[j].Course
			}
			return fac.Groups[i].Name < fac.Groups[j].Name
		})
		master.Faculties = append(master.Faculties, *fac)
	}
	return master
}

// ParseWorkbooks parses every workbook and merges groups into one master tree.
func ParseWorkbooks(refs []Workbook, log *slog.Logger) (schedule.Master, error) {
	if log == nil {
		log = slog.Default()
	}
	var all []schedule.GroupSchedule
	for _, ref := range refs {
		groups, err := ParseFile(ref.Path, ref.FacultyHint, log)
		if err != nil {
			log.Warn("skipping broken schedule file", "file", ref.Path, "error", err)
			continue
		}
		log.Info("parsed schedule file", "file", ref.Path, "groups", len(groups))
		all = append(all, groups...)
	}
	if len(all) == 0 {
		return schedule.Master{}, fmt.Errorf("no groups parsed from available files")
	}
	return GroupsToMaster(all, "", time.Now().UTC()), nil
}

// WriteMaster writes master.yaml atomically.
func WriteMaster(path string, master schedule.Master) error {
	return repo.WriteYAMLAtomic(path, master)
}

// BuildMasterFromInput collects workbooks, parses them and writes master.yaml.
func BuildMasterFromInput(inputDir, masterPath string, sources []Source, fetch bool, log *slog.Logger) (schedule.Master, error) {
	if log == nil {
		log = slog.Default()
	}
	useSources := sources
	if !fetch {
		useSources = nil
	}
	refs, err := CollectWorkbooks(inputDir, useSources, log)
	if err != nil {
		log.Warn("listing schedule workbooks failed", "error", err)
	}
	if len(refs) == 0 {
		return schedule.Master{}, fmt.Errorf("no schedule workbooks found in %s", inputDir)
	}
	master, err := ParseWorkbooks(refs, log)
	if err != nil {
		return schedule.Master{}, err
	}
	if err := WriteMaster(masterPath, master); err != nil {
		return schedule.Master{}, err
	}
	return master, nil
}

func MasterMissing(path string) bool {
	_, err := os.Stat(path)
	return os.IsNotExist(err)
}

func defaultSemester(now time.Time) string {
	year := now.Year()
	if now.Month() < time.August {
		return fmt.Sprintf("%d-%d-2", year-1, year)
	}
	return fmt.Sprintf("%d-%d-1", year, year+1)
}
