package main

import (
    "database/sql"
    "encoding/json"
    "log"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"
    _ "modernc.org/sqlite" // драйвер SQLite без cgo
)

// Модель песни
type Song struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Artist string `json:"artist"`
    Genre  string `json:"genre"`
}

var db *sql.DB

// Инициализация базы данных
func initDB() {
    var err error
    db, err = sql.Open("sqlite", "./songs.db")
    if err != nil {
        log.Fatal(err)
    }

    createTable := `
    CREATE TABLE IF NOT EXISTS songs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT,
        artist TEXT,
        genre TEXT
    );`
    _, err = db.Exec(createTable)
    if err != nil {
        log.Fatal(err)
    }
}

// Получить все песни
func getSongs(w http.ResponseWriter, r *http.Request) {
    rows, err := db.Query("SELECT id, title, artist, genre FROM songs")
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }
    defer rows.Close()

    var songs []Song
    for rows.Next() {
        var s Song
        rows.Scan(&s.ID, &s.Title, &s.Artist, &s.Genre)
        songs = append(songs, s)
    }
    json.NewEncoder(w).Encode(songs)
}

// Получить песню по ID
func getSong(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    row := db.QueryRow("SELECT id, title, artist, genre FROM songs WHERE id = ?", id)
    var s Song
    err := row.Scan(&s.ID, &s.Title, &s.Artist, &s.Genre)
    if err != nil {
        http.Error(w, "Song not found", 404)
        return
    }
    json.NewEncoder(w).Encode(s)
}

// Создать новую песню
func createSong(w http.ResponseWriter, r *http.Request) {
    var s Song
    _ = json.NewDecoder(r.Body).Decode(&s)

    res, err := db.Exec("INSERT INTO songs (title, artist, genre) VALUES (?, ?, ?)", s.Title, s.Artist, s.Genre)
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }
    id, _ := res.LastInsertId()
    s.ID = int(id)
    json.NewEncoder(w).Encode(s)
}

// Обновить песню
func updateSong(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    var s Song
    _ = json.NewDecoder(r.Body).Decode(&s)

    _, err := db.Exec("UPDATE songs SET title=?, artist=?, genre=? WHERE id=?", s.Title, s.Artist, s.Genre, id)
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }
    i, _ := strconv.Atoi(id)
    s.ID = i
    json.NewEncoder(w).Encode(s)
}

// Удалить песню
func deleteSong(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    _, err := db.Exec("DELETE FROM songs WHERE id=?", id)
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }
    w.Write([]byte("Deleted"))
}

func main() {
    initDB()

    r := mux.NewRouter()
    r.HandleFunc("/songs", getSongs).Methods("GET")
    r.HandleFunc("/songs/{id}", getSong).Methods("GET")
    r.HandleFunc("/songs", createSong).Methods("POST")
    r.HandleFunc("/songs/{id}", updateSong).Methods("PUT")
    r.HandleFunc("/songs/{id}", deleteSong).Methods("DELETE")

    log.Println("Server running on http://localhost:8080")
    http.ListenAndServe(":8080", r)
}
