package server

import (
	"encoding/json"
	"net/http"
	"time"
	"upman/config"
	"upman/store"
)

type Handler struct {
	store   store.Store
	checks  []config.Check
	version string
	uptime  time.Time
}

func NewHandler(st store.Store, checks []config.Check, version string) *Handler {
	return &Handler{
		store:   st,
		checks:  checks,
		version: version,
		uptime:  time.Now(),
	}
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":        "ok",
		"version":       h.version,
		"uptime":        time.Since(h.uptime).String(),
		"checks_active": len(h.checks),
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	results, err := h.store.GetAllLatest()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch status")
		return
	}

	checksData := make([]map[string]interface{}, 0, len(h.checks))
	up, down := 0, 0

	for _, check := range h.checks {
		result := results[check.Name]

		url := check.URL
		if url == "" {
			url = check.Host
		}

		checkData := map[string]interface{}{
			"name":        check.Name,
			"url":         url,
			"status":      "unknown",
			"latency_ms":  0,
			"last_check":  nil,
			"uptime_24h":  0.0,
			"tags":        check.Tags,
		}

		if result != nil {
			if result.Success {
				checkData["status"] = "up"
				up++
			} else {
				checkData["status"] = "down"
				down++
			}
			checkData["latency_ms"] = result.Latency.Milliseconds()
			checkData["last_check"] = result.Timestamp.UTC().Format(time.RFC3339)

			uptime, err := h.store.GetUptimePercent(check.Name, time.Now().Add(-24*time.Hour))
			if err == nil {
				checkData["uptime_24h"] = uptime
			}
		}

		checksData = append(checksData, checkData)
	}

	response := map[string]interface{}{
		"checks": checksData,
		"summary": map[string]int{
			"total": len(h.checks),
			"up":    up,
			"down":  down,
		},
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleCheckDetail(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "check name is required")
		return
	}

	var check *config.Check
	for i := range h.checks {
		if h.checks[i].Name == name {
			check = &h.checks[i]
			break
		}
	}

	if check == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "check not found")
		return
	}

	result, err := h.store.GetLatestResult(name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch check")
		return
	}

	url := check.URL
	if url == "" {
		url = check.Host
	}

	response := map[string]interface{}{
		"name": name,
		"url":  url,
	}

	if result != nil {
		if result.Success {
			response["status"] = "up"
		} else {
			response["status"] = "down"
		}
		response["latency_ms"] = result.Latency.Milliseconds()
	}

	uptime24h, _ := h.store.GetUptimePercent(name, time.Now().Add(-24*time.Hour))
	uptime7d, _ := h.store.GetUptimePercent(name, time.Now().Add(-7*24*time.Hour))
	uptime30d, _ := h.store.GetUptimePercent(name, time.Now().Add(-30*24*time.Hour))

	response["uptime_24h"] = uptime24h
	response["uptime_7d"] = uptime7d
	response["uptime_30d"] = uptime30d

	since := time.Now().Add(-24 * time.Hour)
	if sinceParam := r.URL.Query().Get("since"); sinceParam != "" {
		if parsed, err := time.Parse(time.RFC3339, sinceParam); err == nil {
			since = parsed
		}
	}

	limit := 100
	history, err := h.store.GetHistory(name, since, limit)
	if err == nil {
		historyData := make([]map[string]interface{}, len(history))
		for i, h := range history {
			historyData[i] = map[string]interface{}{
				"success":    h.Success,
				"latency_ms": h.Latency.Milliseconds(),
				"timestamp":  h.Timestamp.UTC().Format(time.RFC3339),
			}
		}
		response["history"] = historyData
	}

	incidents, err := h.store.GetIncidents(name, since, 50)
	if err == nil {
		incidentsData := make([]map[string]interface{}, 0, len(incidents))
		for _, inc := range incidents {
			incData := map[string]interface{}{
				"started": inc.Started.UTC().Format(time.RFC3339),
				"error":   inc.Error,
			}
			if inc.Ended != nil {
				incData["ended"] = inc.Ended.UTC().Format(time.RFC3339)
				incData["duration_seconds"] = inc.DurationSeconds
			}
			incidentsData = append(incidentsData, incData)
		}
		response["incidents"] = incidentsData
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleIncidents(w http.ResponseWriter, r *http.Request) {
	since := time.Now().Add(-24 * time.Hour)
	if sinceParam := r.URL.Query().Get("since"); sinceParam != "" {
		if parsed, err := time.Parse(time.RFC3339, sinceParam); err == nil {
			since = parsed
		}
	}

	limit := 50
	incidents, err := h.store.GetAllIncidents(since, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch incidents")
		return
	}

	incidentsData := make([]map[string]interface{}, 0, len(incidents))
	for _, inc := range incidents {
		incData := map[string]interface{}{
			"check_name": inc.CheckName,
			"started":    inc.Started.UTC().Format(time.RFC3339),
			"error":      inc.Error,
		}
		if inc.Ended != nil {
			incData["ended"] = inc.Ended.UTC().Format(time.RFC3339)
			incData["duration_seconds"] = inc.DurationSeconds
		}
		incidentsData = append(incidentsData, incData)
	}

	response := map[string]interface{}{
		"incidents": incidentsData,
	}

	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
		"code":  code,
	})
}
