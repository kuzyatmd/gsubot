package compiler

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"gsubot/internal/schedule"
)

// DecodeMaster parses master.yaml and returns syntax errors with line numbers.
func DecodeMaster(data []byte, file string) (schedule.Master, *yaml.Node, error) {
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return schedule.Master{}, nil, schedule.ValidationErrors{{
			File:    file,
			Line:    yamlErrorLine(err),
			Message: "invalid YAML: " + err.Error(),
		}}
	}
	var master schedule.Master
	if err := node.Decode(&master); err != nil {
		return schedule.Master{}, &node, schedule.ValidationErrors{{
			File:    file,
			Line:    yamlErrorLine(err),
			Message: "cannot decode master: " + err.Error(),
		}}
	}
	if master.Faculties == nil {
		master.Faculties = []schedule.Faculty{}
	}
	for i := range master.Faculties {
		if master.Faculties[i].Groups == nil {
			master.Faculties[i].Groups = []schedule.Group{}
		}
		for j := range master.Faculties[i].Groups {
			if master.Faculties[i].Groups[j].Days == nil {
				master.Faculties[i].Groups[j].Days = map[string][]schedule.Lesson{}
			}
		}
	}
	return master, &node, nil
}

// DecodeOverrides parses overrides.yaml.
func DecodeOverrides(data []byte, file string) (schedule.OverridesFile, *yaml.Node, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return schedule.OverridesFile{Overrides: []schedule.Override{}}, nil, nil
	}
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return schedule.OverridesFile{}, nil, schedule.ValidationErrors{{
			File:    file,
			Line:    yamlErrorLine(err),
			Message: "invalid YAML: " + err.Error(),
		}}
	}
	var ov schedule.OverridesFile
	if err := node.Decode(&ov); err != nil {
		return schedule.OverridesFile{}, &node, schedule.ValidationErrors{{
			File:    file,
			Line:    yamlErrorLine(err),
			Message: "cannot decode overrides: " + err.Error(),
		}}
	}
	if ov.Overrides == nil {
		ov.Overrides = []schedule.Override{}
	}
	return ov, &node, nil
}

// ValidateMaster checks required fields of the unified master tree.
func ValidateMaster(master schedule.Master, node *yaml.Node, file string) schedule.ValidationErrors {
	var errs schedule.ValidationErrors
	if len(master.Faculties) == 0 {
		errs = append(errs, schedule.ValidationError{File: file, Line: nodeLine(node), Message: "faculties list is empty"})
		return errs
	}
	seenSlug := map[string]int{}
	facultiesNode := mappingValue(documentRoot(node), "faculties")
	for i, fac := range master.Faculties {
		facNode := sequenceItem(facultiesNode, i)
		line := nodeLine(facNode)
		slug := strings.TrimSpace(fac.Slug)
		if slug == "" {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Message: "faculty slug is required"})
		} else if prev, ok := seenSlug[slug]; ok {
			errs = append(errs, schedule.ValidationError{
				File: file, Line: line, Faculty: slug,
				Message: fmt.Sprintf("duplicate faculty slug (also at faculty #%d)", prev+1),
			})
		} else {
			seenSlug[slug] = i
		}
		if strings.TrimSpace(fac.Name) == "" {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: slug, Message: "faculty name is required"})
		}
		if len(fac.Groups) == 0 {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: slug, Message: "faculty has no groups"})
		}
		groupsNode := mappingValue(facNode, "groups")
		seenGroup := map[string]struct{}{}
		for j, g := range fac.Groups {
			gNode := sequenceItem(groupsNode, j)
			gLine := nodeLine(gNode)
			name := strings.TrimSpace(g.Name)
			if name == "" {
				errs = append(errs, schedule.ValidationError{File: file, Line: gLine, Faculty: slug, Message: "group name is required"})
				continue
			}
			if _, ok := seenGroup[name]; ok {
				errs = append(errs, schedule.ValidationError{File: file, Line: gLine, Faculty: slug, Group: name, Message: "duplicate group"})
			}
			seenGroup[name] = struct{}{}
			if g.Course < 1 || g.Course > 6 {
				errs = append(errs, schedule.ValidationError{File: file, Line: gLine, Faculty: slug, Group: name, Message: fmt.Sprintf("invalid course %d", g.Course)})
			}
			daysNode := mappingValue(gNode, "days")
			for day, lessons := range g.Days {
				if !schedule.IsValidDay(day) {
					errs = append(errs, schedule.ValidationError{
						File: file, Line: mappingKeyLine(daysNode, day, gLine), Faculty: slug, Group: name,
						Message: fmt.Sprintf("invalid day %q", day),
					})
					continue
				}
				dayNode := mappingValue(daysNode, day)
				for k, lesson := range lessons {
					lLine := nodeLine(sequenceItem(dayNode, k))
					if lLine == 0 {
						lLine = gLine
					}
					errs = append(errs, validateLesson(file, lLine, slug, name, day, lesson)...)
				}
			}
		}
	}
	return errs
}

func validateLesson(file string, line int, faculty, group, day string, lesson schedule.Lesson) schedule.ValidationErrors {
	var errs schedule.ValidationErrors
	if !schedule.IsValidPair(lesson.Pair) {
		errs = append(errs, schedule.ValidationError{
			File: file, Line: line, Faculty: faculty, Group: group,
			Message: fmt.Sprintf("%s: pair must be 1..7, got %d", day, lesson.Pair),
		})
	}
	week := lesson.WeekType
	if week == "" {
		week = schedule.WeekAll
	}
	if !schedule.IsValidWeekType(week) {
		errs = append(errs, schedule.ValidationError{
			File: file, Line: line, Faculty: faculty, Group: group,
			Message: fmt.Sprintf("%s pair %d: invalid week_type %q", day, lesson.Pair, lesson.WeekType),
		})
	}
	if lesson.Subgroup < 0 || lesson.Subgroup > 2 {
		errs = append(errs, schedule.ValidationError{
			File: file, Line: line, Faculty: faculty, Group: group,
			Message: fmt.Sprintf("%s pair %d: subgroup must be 0, 1 or 2", day, lesson.Pair),
		})
	}
	if strings.TrimSpace(lesson.Subject) == "" && !lesson.Canceled {
		errs = append(errs, schedule.ValidationError{
			File: file, Line: line, Faculty: faculty, Group: group,
			Message: fmt.Sprintf("%s pair %d: subject is required", day, lesson.Pair),
		})
	}
	return errs
}

// ValidateOverrides checks override rules against the master tree.
func ValidateOverrides(master schedule.Master, ov schedule.OverridesFile, node *yaml.Node, file string) schedule.ValidationErrors {
	var errs schedule.ValidationErrors
	index := indexMaster(master)
	listNode := mappingValue(documentRoot(node), "overrides")
	for i, item := range ov.Overrides {
		itemNode := sequenceItem(listNode, i)
		line := nodeLine(itemNode)
		fac := strings.TrimSpace(item.Faculty)
		group := strings.TrimSpace(item.Group)
		day := strings.TrimSpace(item.Day)
		if fac == "" {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Message: "override faculty is required"})
		}
		if group == "" {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Message: "override group is required"})
		}
		if !schedule.IsValidDay(day) {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: fmt.Sprintf("invalid day %q", item.Day)})
		}
		if !schedule.IsValidPair(item.Pair) {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: fmt.Sprintf("pair must be 1..7, got %d", item.Pair)})
		}
		if item.WeekType != "" && !schedule.IsValidWeekType(item.WeekType) {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: fmt.Sprintf("invalid week_type %q", item.WeekType)})
		}
		if item.Subgroup != nil && (*item.Subgroup < 0 || *item.Subgroup > 2) {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: "subgroup must be 0, 1 or 2"})
		}
		if !schedule.IsValidAction(item.Action) {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: fmt.Sprintf("invalid action %q", item.Action)})
		}
		if item.Action == schedule.ActionAdd && (item.Data.Subject == nil || strings.TrimSpace(*item.Data.Subject) == "") {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: "add override requires data.subject"})
		}
		if item.Action == schedule.ActionReplace && patchEmpty(item.Data) {
			errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: "replace override requires at least one data field"})
		}
		if fac != "" && group != "" {
			if _, ok := index[fac]; !ok {
				errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: "unknown faculty"})
			} else if _, ok := index[fac][group]; !ok {
				errs = append(errs, schedule.ValidationError{File: file, Line: line, Faculty: fac, Group: group, Message: "unknown group"})
			}
		}
	}
	return errs
}

func patchEmpty(p schedule.LessonPatch) bool {
	return p.Time == nil && p.WeekType == nil && p.Subgroup == nil && p.Subject == nil &&
		p.Type == nil && p.Teacher == nil && p.Room == nil && p.Pair == nil
}

func indexMaster(master schedule.Master) map[string]map[string]schedule.Group {
	out := map[string]map[string]schedule.Group{}
	for _, fac := range master.Faculties {
		groups := map[string]schedule.Group{}
		for _, g := range fac.Groups {
			groups[g.Name] = g
		}
		out[fac.Slug] = groups
	}
	return out
}

func yamlErrorLine(err error) int {
	if err == nil {
		return 0
	}
	msg := err.Error()
	// yaml: line 12: ...
	const prefix = "line "
	if i := strings.Index(msg, prefix); i >= 0 {
		n := 0
		for _, r := range msg[i+len(prefix):] {
			if r < '0' || r > '9' {
				break
			}
			n = n*10 + int(r-'0')
		}
		return n
	}
	return 0
}

func documentRoot(node *yaml.Node) *yaml.Node {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		return node.Content[0]
	}
	return node
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	node = documentRoot(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func mappingKeyLine(node *yaml.Node, key string, fallback int) int {
	node = documentRoot(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return fallback
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			if node.Content[i].Line > 0 {
				return node.Content[i].Line
			}
		}
	}
	return fallback
}

func sequenceItem(node *yaml.Node, i int) *yaml.Node {
	if node == nil || node.Kind != yaml.SequenceNode || i < 0 || i >= len(node.Content) {
		return nil
	}
	return node.Content[i]
}

func nodeLine(node *yaml.Node) int {
	if node == nil {
		return 0
	}
	return node.Line
}
