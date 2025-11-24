package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type Handlers struct {
	repo *Repo
	rdb  *redis.Client
}

func NewHandlers(r *Repo, rd *redis.Client) *Handlers {
	return &Handlers{r, rd}
}

func (h *Handlers) JobsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	switch r.Method {
	case "POST":
		var j Job
		json.NewDecoder(r.Body).Decode(&j)
		if err := h.repo.CreateJob(ctx, &j); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(j)

	case "GET":
		loc := r.URL.Query().Get("location")
		minSalary := 0
		if val := r.URL.Query().Get("min_salary"); val != "" {
			fmt.Sscanf(val, "%d", &minSalary)
		}
		skills := r.URL.Query()["skill"]

		cacheKey := SerializeQuery("jobs", map[string]interface{}{
			"location":   loc,
			"min_salary": minSalary,
			"skills":     skills,
		})

		// Check Redis
		if cached, err := h.rdb.Get(ctx, cacheKey).Bytes(); err == nil {
			w.Header().Set("Content-Type", "application/json")
			w.Write(cached)
			return
		}

		// Query DB
		jobs, err := h.repo.QueryJobs(ctx, loc, minSalary, skills)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		out, _ := json.Marshal(jobs)
		h.rdb.Set(ctx, cacheKey, out, 60*time.Second)

		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	}
}

func (h *Handlers) JobByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/jobs/")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}

	j, err := h.repo.GetJob(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if j == nil {
		http.NotFound(w, r)
		return
	}

	json.NewEncoder(w).Encode(j)
}

func (h *Handlers) MatchHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Skills            []string `json:"skills"`
		PreferredLocation string   `json:"preferred_location"`
		ExpectedSalary    int      `json:"expected_salary"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	// Fetch all jobs
	jobs, err := h.repo.QueryJobs(r.Context(), "", 0, []string{})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// Score
	type Res struct {
		ID    uuid.UUID `json:"id"`
		Title string    `json:"title"`
		Score int       `json:"score"`
	}

	var result []Res
	for _, j := range jobs {
		score := ComputeScore(j, req.Skills, req.PreferredLocation, req.ExpectedSalary)
		result = append(result, Res{j.ID, j.Title, score})
	}

	// Sort by score
	sort.Slice(result, func(i, j int) bool {
		return result[i].Score > result[j].Score
	})

	if len(result) > 5 {
		result = result[:5]
	}

	json.NewEncoder(w).Encode(result)
}
