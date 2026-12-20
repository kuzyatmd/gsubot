package parser

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	spaceRe     = regexp.MustCompile(`\s+`)
	teacherRe   = regexp.MustCompile(`(?i)([A-ZА-ЯЁ][A-Za-zА-Яа-яЁё'’\-]+)\s+([A-ZА-ЯЁ]\.\s*[A-ZА-ЯЁ]\.?)`)
	roomTokenRe = regexp.MustCompile(`(?i)(?:к\.\s*\d+\s*,\s*)?(?:ауд\.\s*|room\.\s*)?\d+(?:-\d+(?:\.\d+)?)?(?:\s*(?:л|пр|п|лаб)\.?)?`)
	courseRe    = regexp.MustCompile(`(?i)(\d+)\s*курс`)
	groupRe     = regexp.MustCompile(`(?i)^[A-ZА-ЯЁа-яё][A-ZА-ЯЁа-яёA-Za-z0-9]*-\d{2,}$`)
	timeRangeRe = regexp.MustCompile(`(\d{1,2})[:.](\d{2})\s*[-–—]\s*(\d{1,2})[:.](\d{2})`)
	timeStartRe = regexp.MustCompile(`^(\d{1,2})[:.](\d{2})(?::\d{2})?$`)
)

var dayNames = map[string]string{
	"понедельник": "monday", "пн": "monday", "monday": "monday",
	"вторник": "tuesday", "вт": "tuesday", "tuesday": "tuesday",
	"среда": "wednesday", "ср": "wednesday", "wednesday": "wednesday",
	"четверг": "thursday", "чт": "thursday", "thursday": "thursday",
	"пятница": "friday", "пт": "friday", "friday": "friday",
	"суббота": "saturday", "сб": "saturday", "saturday": "saturday",
	"воскресенье": "sunday", "вс": "sunday", "sunday": "sunday",
}

var pairByStart = map[string]int{
	"09:00": 1, "9:00": 1,
	"10:45": 2,
	"12:40": 3,
	"14:35": 4,
	"16:30": 5,
	"18:15": 6,
}

var pairEndByStart = map[string]string{
	"09:00": "10:35",
	"10:45": "12:20",
	"12:40": "14:15",
	"14:35": "16:10",
	"16:30": "18:05",
	"18:15": "19:50",
}

func collapseSpace(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimSpace(s)
	return spaceRe.ReplaceAllString(s, " ")
}

func normalizeMultiline(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = collapseSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func parseDay(s string) string {
	key := strings.ToLower(collapseSpace(s))
	key = strings.Trim(key, ".:")
	return dayNames[key]
}

func parseCourseLabel(s string) int {
	m := courseRe.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func courseFromGroup(name string) int {
	name = collapseSpace(name)
	i := strings.LastIndex(name, "-")
	if i < 0 || i+1 >= len(name) {
		return 0
	}
	digits := name[i+1:]
	if len(digits) == 0 || !unicode.IsDigit(rune(digits[0])) {
		return 0
	}
	return int(digits[0] - '0')
}

func looksLikeGroup(s string) bool {
	s = collapseSpace(s)
	if s == "" || parseCourseLabel(s) > 0 {
		return false
	}
	return groupRe.MatchString(s)
}

func parsePairTime(raw string) (pair int, clock string, ok bool) {
	raw = collapseSpace(raw)
	if raw == "" {
		return 0, "", false
	}
	if m := timeRangeRe.FindStringSubmatch(raw); m != nil {
		start := padTime(m[1], m[2])
		end := padTime(m[3], m[4])
		pair = pairByStart[start]
		if pair == 0 {
			pair = pairByStart[strings.TrimPrefix(start, "0")]
		}
		return pair, start + "-" + end, true
	}
	if m := timeStartRe.FindStringSubmatch(raw); m != nil {
		start := padTime(m[1], m[2])
		pair = pairByStart[start]
		end := pairEndByStart[start]
		if end == "" {
			end = addMinutes(start, 95)
		}
		return pair, start + "-" + end, pair > 0 || start != ""
	}
	if f, err := strconv.ParseFloat(strings.ReplaceAll(raw, ",", "."), 64); err == nil && f > 0 && f < 1.5 {
		// Excel stores time as a fraction of a day; values > 1 are datetimes.
		frac := f
		if f >= 1 {
			frac = f - float64(int(f))
		}
		minutes := int(frac*24*60 + 0.5)
		start := padTime(strconv.Itoa(minutes/60), fmtMinutes(minutes%60))
		pair = pairByStart[start]
		end := pairEndByStart[start]
		if end == "" {
			end = addMinutes(start, 95)
		}
		if pair == 0 && start != "" {
			// Keep unknown slots but still return a clock range.
			return 0, start + "-" + end, true
		}
		return pair, start + "-" + end, true
	}
	return 0, "", false
}

func padTime(h, m string) string {
	hi, _ := strconv.Atoi(h)
	mi, _ := strconv.Atoi(m)
	return sprintf2(hi) + ":" + sprintf2(mi)
}

func sprintf2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func fmtMinutes(n int) string {
	return sprintf2(n)
}

func addMinutes(start string, add int) string {
	parts := strings.Split(start, ":")
	if len(parts) != 2 {
		return start
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	total := h*60 + m + add
	return sprintf2(total/60) + ":" + sprintf2(total%60)
}

type parsedCell struct {
	Subject string
	Type    string
	Teacher string
	Room    string
}

func parseLessonCell(raw string) (parsedCell, bool) {
	text := normalizeMultiline(raw)
	if text == "" {
		return parsedCell{}, false
	}
	flat := collapseSpace(strings.ReplaceAll(text, "\n", " | "))
	if flat == "" || flat == "|" {
		return parsedCell{}, false
	}

	teacher := ""
	if loc := teacherRe.FindAllStringIndex(flat, -1); len(loc) > 0 {
		teacher = collapseSpace(flat[loc[0][0]:])
		flat = strings.TrimSpace(strings.Trim(flat[:loc[0][0]], " |,;"))
	}

	room := ""
	if m := roomTokenRe.FindAllString(flat, -1); len(m) > 0 {
		// Prefer the last room-like token; subject may contain numbers rarely.
		cand := collapseSpace(m[len(m)-1])
		if looksLikeRoom(cand) {
			room = cand
			if i := strings.LastIndex(flat, m[len(m)-1]); i >= 0 {
				flat = strings.TrimSpace(strings.Trim(flat[:i]+flat[i+len(m[len(m)-1]):], " |,;"))
			}
		}
	}

	subject := collapseSpace(strings.ReplaceAll(flat, "|", " "))
	subject = strings.Trim(subject, " |,;")
	if subject == "" && teacher == "" && room == "" {
		return parsedCell{}, false
	}
	if subject == "" {
		subject = collapseSpace(raw)
	}

	return parsedCell{
		Subject: subject,
		Type:    detectLessonType(subject, room, raw),
		Teacher: teacher,
		Room:    room,
	}, subject != ""
}

func looksLikeRoom(s string) bool {
	s = strings.ToLower(collapseSpace(s))
	if s == "" {
		return false
	}
	if strings.Contains(s, "ауд") || strings.Contains(s, "к.") || strings.Contains(s, "room") {
		return true
	}
	// 4-13, 2-1л, 2-5.2, 111
	digit := false
	for _, r := range s {
		if unicode.IsDigit(r) {
			digit = true
			break
		}
	}
	return digit && len([]rune(s)) <= 16
}

func detectLessonType(subject, room, raw string) string {
	blob := strings.ToLower(subject + " " + room + " " + raw)
	switch {
	case strings.Contains(blob, "лаб"):
		return "Лабораторная"
	case strings.Contains(blob, "лекц"):
		return "Лекция"
	case strings.Contains(blob, "семинар"):
		return "Семинар"
	case strings.Contains(blob, "практ"):
		return "Практика"
	}
	roomLower := strings.ToLower(strings.TrimSpace(room))
	switch {
	case strings.HasSuffix(roomLower, "лаб") || strings.HasSuffix(roomLower, "лаб."):
		return "Лабораторная"
	case strings.HasSuffix(roomLower, "пр") || strings.HasSuffix(roomLower, "пр.") || strings.HasSuffix(roomLower, "п"):
		return "Практика"
	case strings.HasSuffix(roomLower, "л") || strings.HasSuffix(roomLower, "л."):
		return "Лекция"
	}
	return ""
}
