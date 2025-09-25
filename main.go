package main

import (
	"log"
	"net/http"
	"os"

	gen "Acouning/internal/database/gen"
	"Acouning/internal/handlers"
	"Acouning/internal/services"
	"database/sql"
	_ "github.com/lib/pq"
)

func main() {
	// init DB (simple DSN via env; adjust as needed). If DB is not configured, start with nil services that require DB.
	dsn := os.Getenv("DATABASE_URL")
	var db *sql.DB
	var err error
	if dsn != "" {
		db, err = sql.Open("postgres", dsn)
		if err != nil {
			log.Fatalf("db open error: %v", err)
		}
		if err = db.Ping(); err != nil {
			log.Fatalf("db ping error: %v", err)
		}
	}

	// wire services if db is available
	var users *services.UserService
	var expenses *services.ExpensesService
	var journal *services.JournalService
	var payments *services.PaymentsService
	var reports *services.ReportsService
	var revenues *services.RevenuesService
	var userActions *services.UserActionsService
	var counterparties *services.CounterpartiesService
	var projects *services.ProjectsService
	if db != nil {
		// sqlc needs only DBTX; pass *sql.DB
		_ = gen.New(db)
		users = services.NewUserService(db)
		expenses = services.NewExpensesService(db)
		journal = services.NewJournalService(db)
		payments = services.NewPaymentsService(db)
		reports = services.NewReportsService(db)
		revenues = services.NewRevenuesService(db)
		userActions = services.NewUserActionsService(db)
		counterparties = services.NewCounterpartiesService(db)
		projects = services.NewProjectsService(db)
	}

	r := handlers.SetupRouter(handlers.RouterConfig{
		Users:          users,
		Expenses:       expenses,
		Journal:        journal,
		Payments:       payments,
		Reports:        reports,
		Revenues:       revenues,
		UserActions:    userActions,
		Counterparties: counterparties,
		Projects:       projects,
	})

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
