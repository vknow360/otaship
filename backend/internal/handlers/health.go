package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func HealthCheckDB(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dbErr := db.Ping(r.Context())

		status := "ok"
		httpStatus := http.StatusOK

		if dbErr != nil {
			status = "degraded"
			httpStatus = http.StatusServiceUnavailable
		}

		result := map[string]interface{}{
			"status": status,
			"db":     statusString(dbErr),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(httpStatus)
		json.NewEncoder(w).Encode(result)
	}
}

func HealthCheck(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// dbErr := db.Ping(r.Context())

		status := "ok"
		httpStatus := http.StatusOK

		// if dbErr != nil {
		// 	status = "degraded"
		// 	httpStatus = http.StatusServiceUnavailable
		// }

		result := map[string]interface{}{
			"status": status,
			//"db":     "ok",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(httpStatus)
		json.NewEncoder(w).Encode(result)
	}
}

func statusString(err error) string {
	if err != nil {
		slog.Error("Database error", slog.Any("error", err))
		return "error"
	}
	return "ok"
}
