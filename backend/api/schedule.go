package api

import "net/http"

func GetSchedule(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"lessons": []map[string]any{
			{
				"pair_number": 3,
				"time":        "12:40 – 14:15",
				"subject":     "Белорусский язык (профессиональная лексика)",
				"room":        "к.3, ауд. 237",
				"teacher":     "Федорова Е.Н",
				"subgroup":    0,
				"week":        "above",
			},
			{
				"pair_number": 4,
				"time":        "14:35 – 16:10",
				"subject":     "Иностранный язык",
				"room":        "4-11",
				"teacher":     "Чернякова Е.А",
				"subgroup":    0,
				"week":        "above",
			},
		},
	})
}
