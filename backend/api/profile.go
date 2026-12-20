package api

import "net/http"

func GetMeta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"currentWeek": "above",
		"faculties": []map[string]any{
			{
				"key":   "math",
				"name":  "Факультет математики и ТП",
				"short": "Матфак",
				"courses": map[string][]string{
					"1 курс": {"ИТП-11", "ПИ-11", "ПМ-11"},
					"2 курс": {"ИТП-21", "ПИ-21"},
				},
			},
		},
	})
}
