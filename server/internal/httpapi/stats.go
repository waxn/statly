package httpapi

import (
	"net/http"
	"strconv"
	"time"
)

// parseRange reads ?from & ?to (RFC3339) query params, defaulting to the last
// 24 hours.
func parseRange(r *http.Request) (from, to time.Time) {
	to = time.Now().UTC()
	from = to.Add(-24 * time.Hour)
	if v := r.URL.Query().Get("from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			from = t
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			to = t
		}
	}
	return from, to
}

func queryInt(r *http.Request, key string, def int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	from, to := parseRange(r)
	o, err := s.store.Overview(r.Context(), from, to)
	if err != nil {
		s.dbError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) handleInputSeries(w http.ResponseWriter, r *http.Request) {
	from, to := parseRange(r)
	// bucket in minutes, default 60.
	mins := queryInt(r, "bucket_minutes", 60)
	if mins < 1 {
		mins = 1
	}
	points, err := s.store.InputTimeSeries(r.Context(), from, to, time.Duration(mins)*time.Minute)
	if err != nil {
		s.dbError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"points": points})
}

func (s *Server) handleTopApps(w http.ResponseWriter, r *http.Request) {
	from, to := parseRange(r)
	limit := queryInt(r, "limit", 10)
	rows, err := s.store.TopApps(r.Context(), from, to, limit)
	if err != nil {
		s.dbError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"apps": rows})
}

func (s *Server) handleTopSites(w http.ResponseWriter, r *http.Request) {
	from, to := parseRange(r)
	limit := queryInt(r, "limit", 10)
	rows, err := s.store.TopSites(r.Context(), from, to, limit)
	if err != nil {
		s.dbError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sites": rows})
}
