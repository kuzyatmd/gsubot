package schedule

import (
	"strings"
	"unicode"
)

var cyrToLat = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

// Slug transliterates a label into a filesystem- and URL-safe identifier.
func Slug(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if lat, ok := cyrToLat[r]; ok {
			b.WriteString(lat)
			prevDash = false
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			prevDash = false
			continue
		}
		if r == '-' || r == '_' || unicode.IsSpace(r) {
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// FacultyInfo is a catalog entry used by the xlsx parser.
type FacultyInfo struct {
	Slug  string
	Short string
	Full  string
	Keys  []string
}

var FacultyCatalog = []FacultyInfo{
	{Slug: "fmtp", Short: "ФМиТП", Full: "Факультет математики и технологий программирования", Keys: []string{"математики и технологий программирования", "фмитп", "fmtp", "матфак"}},
	{Slug: "bio", Short: "Биофак", Full: "Биологический факультет", Keys: []string{"биологический факультет", "биофак"}},
	{Slug: "ffit", Short: "ФФиИТ", Full: "Факультет физики и информационных технологий", Keys: []string{"физики и информационных технологий", "ффиит", "физики и ит", "ffit", "phys"}},
	{Slug: "phil", Short: "Филфак", Full: "Филологический факультет", Keys: []string{"филологический факультет", "филфак"}},
	{Slug: "psych", Short: "ФПиП", Full: "Факультет психологии и педагогики", Keys: []string{"психологии и педагогики"}},
	{Slug: "hist", Short: "ФИМК", Full: "Факультет истории и межкультурных коммуникаций", Keys: []string{"истории и межкультурных коммуникаций"}},
	{Slug: "econ", Short: "Экономфак", Full: "Экономический факультет", Keys: []string{"экономический факультет", "экономфак"}},
	{Slug: "flang", Short: "ФИЯ", Full: "Факультет иностранных языков", Keys: []string{"иностранных языков"}},
	{Slug: "law", Short: "Юрфак", Full: "Юридический факультет", Keys: []string{"юридический факультет", "юрфак"}},
	{Slug: "geo", Short: "ГГФ", Full: "Геолого-географический факультет", Keys: []string{"геолого-географический"}},
	{Slug: "sport", Short: "ФФК", Full: "Факультет физической культуры", Keys: []string{"физической культуры"}},
}

func LookupFaculty(text, hint string) FacultyInfo {
	blob := strings.ToLower(strings.TrimSpace(text + " " + hint))
	if hint != "" {
		h := strings.ToLower(strings.TrimSpace(hint))
		for _, f := range FacultyCatalog {
			if f.Slug == h {
				return f
			}
		}
	}
	for _, f := range FacultyCatalog {
		if containsAny(blob, f.Keys) || strings.Contains(blob, strings.ToLower(f.Full)) {
			return f
		}
	}
	name := extractFacultyName(text)
	if name == "" {
		name = strings.TrimSpace(hint)
	}
	if name == "" {
		name = "unknown"
	}
	slug := Slug(name)
	if slug == "" {
		slug = "unknown"
	}
	return FacultyInfo{Slug: slug, Short: name, Full: name}
}

func containsAny(blob string, keys []string) bool {
	for _, k := range keys {
		if k != "" && strings.Contains(blob, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

func extractFacultyName(text string) string {
	lower := strings.ToLower(text)
	for _, prefix := range []string{"факультета ", "факультет "} {
		if i := strings.Index(lower, prefix); i >= 0 {
			rest := strings.TrimSpace(text[i+len(prefix):])
			rest = strings.Trim(rest, " \t\n\r.,;")
			if rest != "" {
				return collapseFacultySpace(rest)
			}
		}
	}
	return ""
}

func collapseFacultySpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
