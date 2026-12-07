package serve

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

type user struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func newDB() *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	// a single connection keeps the in-memory database alive and shared
	db.SetMaxOpenConns(1)
	stmts := []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT)`,
		`INSERT INTO users (id, name, email) VALUES (1, 'alice', 'alice@example.com'), (2, 'bob', 'bob@example.com'), (3, 'admin', 'admin@example.com')`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			log.Fatal(err)
		}
	}
	return db
}

func scan(rows *sql.Rows) ([]user, error) {
	defer rows.Close()
	users := []user{}
	for rows.Next() {
		var u user
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// RunServer serves a user search API backed by an in-memory SQLite database.
//
// vulnerable: GET /users?name= and POST /search ({"name": ...}) concatenate the
// parameter into the SQL statement, database errors are returned to the
// client and boolean conditions change the result.
//
// fixed: the statement is parameterised and errors are generic.
func RunServer(port string, vulnerable bool) {
	db := newDB()

	search := func(name string) ([]user, error) {
		if vulnerable {
			rows, err := db.Query("SELECT id, name, email FROM users WHERE name = '" + name + "'")
			if err != nil {
				return nil, err
			}
			return scan(rows)
		}
		rows, err := db.Query("SELECT id, name, email FROM users WHERE name = ?", name)
		if err != nil {
			return nil, err
		}
		return scan(rows)
	}

	respond := func(w http.ResponseWriter, name string) {
		w.Header().Set("Content-Type", "application/json")
		users, err := search(name)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			if vulnerable {
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			} else {
				json.NewEncoder(w).Encode(map[string]string{"error": "internal server error"})
			}
			return
		}
		json.NewEncoder(w).Encode(users)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		respond(w, r.URL.Query().Get("name"))
	})
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Name string `json:"name"`
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err := json.Unmarshal(raw, &body); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":"invalid JSON body"}`)
			return
		}
		respond(w, body.Name)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
