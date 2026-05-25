package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Challenge struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Days        int    `json:"days"`
	CreatedAt   string `json:"created_at"`
}

type Participant struct {
	ID          int    `json:"id"`
	ChallengeID int    `json:"challenge_id"`
	Nickname    string `json:"nickname"`
	JoinedAt    string `json:"joined_at"`
}

type Checkin struct {
	ID            int    `json:"id"`
	ChallengeID   int    `json:"challenge_id"`
	ParticipantID int    `json:"participant_id"`
	Nickname      string `json:"nickname"`
	CheckinDate   string `json:"checkin_date"`
}

type ChallengeDetail struct {
	Challenge
	ParticipantCount  int     `json:"participant_count"`
	TodayCheckinCount int     `json:"today_checkin_count"`
	DaysPassed        int     `json:"days_passed"`
	IsCompleted       bool    `json:"is_completed"`
}

type ParticipantDetail struct {
	Participant
	CheckinCount    int     `json:"checkin_count"`
	CompletionRate  float64 `json:"completion_rate"`
	CheckedInToday  bool    `json:"checked_in_today"`
}

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./challenge.db")
	if err != nil {
		log.Fatal(err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS challenges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		days INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS participants (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		challenge_id INTEGER NOT NULL,
		nickname TEXT NOT NULL,
		joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(challenge_id, nickname)
	);

	DROP TABLE IF EXISTS checkins;
	CREATE TABLE checkins (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		challenge_id INTEGER NOT NULL,
		participant_id INTEGER NOT NULL,
		nickname TEXT NOT NULL,
		checkin_date DATE NOT NULL,
		UNIQUE(challenge_id, nickname, checkin_date)
	);
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}
}

func today() string {
	return time.Now().Format("2006-01-02")
}

func elapsedDays(startDate string, totalDays int) int {
	startTime, _ := time.Parse("2006-01-02 15:04:05", startDate)
	endTime, _ := time.Parse("2006-01-02", today())
	diffDays := int(endTime.Sub(startTime).Hours()/24) + 1
	if diffDays < 1 {
		diffDays = 1
	}
	if diffDays > totalDays {
		diffDays = totalDays
	}
	return diffDays
}

func createChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var c Challenge
	err := json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if c.Title == "" || c.Days <= 0 {
		http.Error(w, "Invalid challenge data", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO challenges (title, description, days) VALUES (?, ?, ?)",
		c.Title, c.Description, c.Days)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	c.ID = int(id)
	c.CreatedAt = time.Now().Format("2006-01-02 15:04:05")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func joinChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var p Participant
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	p.Nickname = strings.TrimSpace(p.Nickname)
	if p.ChallengeID == 0 || p.Nickname == "" {
		http.Error(w, "Invalid participant data", http.StatusBadRequest)
		return
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM challenges WHERE id = ?", p.ChallengeID).Scan(&count)
	if err != nil || count == 0 {
		http.Error(w, "Challenge not found", http.StatusNotFound)
		return
	}

	result, err := db.Exec("INSERT INTO participants (challenge_id, nickname) VALUES (?, ?)",
		p.ChallengeID, p.Nickname)
	if err != nil {
		http.Error(w, "Nickname already exists in this challenge", http.StatusConflict)
		return
	}

	id, _ := result.LastInsertId()
	p.ID = int(id)
	p.JoinedAt = time.Now().Format("2006-01-02 15:04:05")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func checkin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ChallengeID   int    `json:"challenge_id"`
		ParticipantID int    `json:"participant_id"`
		Nickname      string `json:"nickname"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.ChallengeID == 0 || (req.ParticipantID == 0 && req.Nickname == "") {
		http.Error(w, "Invalid checkin data", http.StatusBadRequest)
		return
	}

	var participantID int
	var nickname string
	if req.ParticipantID > 0 {
		err = db.QueryRow("SELECT id, nickname FROM participants WHERE id = ? AND challenge_id = ?",
			req.ParticipantID, req.ChallengeID).Scan(&participantID, &nickname)
	} else {
		req.Nickname = strings.TrimSpace(req.Nickname)
		err = db.QueryRow("SELECT id, nickname FROM participants WHERE nickname = ? AND challenge_id = ?",
			req.Nickname, req.ChallengeID).Scan(&participantID, &nickname)
	}
	if err != nil {
		http.Error(w, "Participant not found", http.StatusNotFound)
		return
	}

	nickname = strings.TrimSpace(nickname)
	todayDate := today()
	_, err = db.Exec("INSERT INTO checkins (challenge_id, participant_id, nickname, checkin_date) VALUES (?, ?, ?, ?)",
		req.ChallengeID, participantID, nickname, todayDate)
	if err != nil {
		http.Error(w, "今天已经打卡过了", http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"checkin_date": todayDate,
		"nickname":     nickname,
	})
}

func listChallenges(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.Query(`
		SELECT c.id, c.title, c.description, c.days, c.created_at,
		       COUNT(DISTINCT p.id) as participant_count
		FROM challenges c
		LEFT JOIN participants p ON c.id = p.challenge_id
		GROUP BY c.id
		ORDER BY c.created_at DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var challenges []map[string]interface{}
	for rows.Next() {
		var c Challenge
		var participantCount int
		err = rows.Scan(&c.ID, &c.Title, &c.Description, &c.Days, &c.CreatedAt, &participantCount)
		if err != nil {
			continue
		}

		daysPassed := elapsedDays(c.CreatedAt, c.Days)

		challenges = append(challenges, map[string]interface{}{
			"id":               c.ID,
			"title":            c.Title,
			"description":      c.Description,
			"days":             c.Days,
			"created_at":       c.CreatedAt,
			"participant_count": participantCount,
			"days_passed":      daysPassed,
			"is_completed":     daysPassed >= c.Days,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(challenges)
}

func getChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Path[len("/api/challenges/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid challenge ID", http.StatusBadRequest)
		return
	}

	var c Challenge
	err = db.QueryRow("SELECT id, title, description, days, created_at FROM challenges WHERE id = ?", id).
		Scan(&c.ID, &c.Title, &c.Description, &c.Days, &c.CreatedAt)
	if err != nil {
		http.Error(w, "Challenge not found", http.StatusNotFound)
		return
	}

	var participantCount int
	db.QueryRow("SELECT COUNT(*) FROM participants WHERE challenge_id = ?", id).Scan(&participantCount)

	var todayCheckinCount int
	db.QueryRow("SELECT COUNT(DISTINCT nickname) FROM checkins WHERE challenge_id = ? AND checkin_date = ?",
		id, today()).Scan(&todayCheckinCount)

	daysPassed := elapsedDays(c.CreatedAt, c.Days)

	detail := ChallengeDetail{
		Challenge:         c,
		ParticipantCount:  participantCount,
		TodayCheckinCount: todayCheckinCount,
		DaysPassed:        daysPassed,
		IsCompleted:       daysPassed >= c.Days,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(detail)
}

func getParticipants(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Path[len("/api/challenges/") : len(r.URL.Path)-len("/participants")]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid challenge ID", http.StatusBadRequest)
		return
	}

	var createdDate string
	var totalDays int
	err = db.QueryRow("SELECT created_at, days FROM challenges WHERE id = ?", id).
		Scan(&createdDate, &totalDays)
	if err != nil {
		http.Error(w, "Challenge not found", http.StatusNotFound)
		return
	}

	daysPassed := elapsedDays(createdDate, totalDays)

	rows, err := db.Query(`
		SELECT p.id, p.nickname, p.joined_at,
		       COUNT(c.id) as checkin_count,
		       MAX(CASE WHEN c.checkin_date = ? THEN 1 ELSE 0 END) as checked_in_today
		FROM participants p
		LEFT JOIN checkins c ON p.id = c.participant_id AND p.challenge_id = c.challenge_id
		WHERE p.challenge_id = ?
		GROUP BY p.id
		ORDER BY checkin_count DESC, p.joined_at ASC
	`, today(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var participants []map[string]interface{}
	for rows.Next() {
		var p Participant
		var checkinCount int
		var checkedInToday int
		err = rows.Scan(&p.ID, &p.Nickname, &p.JoinedAt, &checkinCount, &checkedInToday)
		if err != nil {
			continue
		}

		completionRate := 0.0
		if daysPassed > 0 {
			completionRate = float64(checkinCount) / float64(daysPassed) * 100
		}

		participants = append(participants, map[string]interface{}{
			"id":             p.ID,
			"nickname":       p.Nickname,
			"joined_at":      p.JoinedAt,
			"checkin_count":  checkinCount,
			"completion_rate": fmt.Sprintf("%.1f", completionRate),
			"checked_in_today": checkedInToday == 1,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"days_passed":  daysPassed,
		"participants": participants,
	})
}

func main() {
	initDB()
	defer db.Close()

	http.HandleFunc("/api/challenges", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			listChallenges(w, r)
		} else if r.Method == http.MethodPost {
			createChallenge(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/challenges/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/api/challenges/join" {
			joinChallenge(w, r)
			return
		}
		if path == "/api/challenges/checkin" {
			checkin(w, r)
			return
		}
		if len(path) > len("/api/challenges/") {
			if path[len(path)-len("/participants"):] == "/participants" {
				getParticipants(w, r)
				return
			}
		}
		getChallenge(w, r)
	})

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	fmt.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
