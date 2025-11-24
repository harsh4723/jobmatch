package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	pg, err := pgxpool.New(ctx, "postgres://postgres:postgres@postgres:5432/jobsdb")
	if err != nil {
		log.Fatal(err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: "redis:6379"})

	repo := NewRepo(pg)
	h := NewHandlers(repo, rdb)

	http.HandleFunc("/jobs", h.JobsHandler)
	http.HandleFunc("/jobs/", h.JobByIDHandler)
	http.HandleFunc("/match", h.MatchHandler)

	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
