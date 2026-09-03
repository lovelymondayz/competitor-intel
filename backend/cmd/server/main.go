package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "/app/data/intel.db"
	}
	os.MkdirAll(filepath.Dir(dbPath), 0755)

	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		panic(err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS competitors (
		id TEXT PRIMARY KEY, name TEXT, website TEXT, created_at TEXT
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS clients (
		id TEXT PRIMARY KEY, name TEXT, created_at TEXT
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS monitored_changes (
		id TEXT PRIMARY KEY, competitor_id TEXT, change_type TEXT, description TEXT, detected_at TEXT
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS reports (
		id TEXT PRIMARY KEY, client_id TEXT, content TEXT, created_at TEXT
	)`)
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func root(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"service": "Competitor Intel API", "version": "1.0.0"})
}

type CompetitorReq struct {
	Name    string `json:"name" binding:"required"`
	Website string `json:"website"`
}

func addCompetitor(c *gin.Context) {
	var req CompetitorReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cid := uuid.New().String()
	_, err := db.Exec("INSERT INTO competitors (id,name,website,created_at) VALUES (?,?,?,?)",
		cid, req.Name, req.Website, time.Now().Format(time.RFC3339))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"competitor_id": cid, "message": fmt.Sprintf("Tracking %s", req.Name)})
}

func listCompetitors(c *gin.Context) {
	rows, err := db.Query("SELECT * FROM competitors ORDER BY created_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var comps []gin.H
	for rows.Next() {
		var id, name, website, createdAt string
		rows.Scan(&id, &name, &website, &createdAt)
		comps = append(comps, gin.H{"id": id, "name": name, "website": website, "created_at": createdAt})
	}
	c.JSON(http.StatusOK, gin.H{"competitors": comps})
}

type ClientReq struct {
	Name string `json:"name" binding:"required"`
}

func addClient(c *gin.Context) {
	var req ClientReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cid := uuid.New().String()
	_, err := db.Exec("INSERT INTO clients (id,name,created_at) VALUES (?,?,?)",
		cid, req.Name, time.Now().Format(time.RFC3339))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"client_id": cid})
}

func listClients(c *gin.Context) {
	rows, err := db.Query("SELECT * FROM clients ORDER BY created_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var clients []gin.H
	for rows.Next() {
		var id, name, createdAt string
		rows.Scan(&id, &name, &createdAt)
		clients = append(clients, gin.H{"id": id, "name": name, "created_at": createdAt})
	}
	c.JSON(http.StatusOK, gin.H{"clients": clients})
}

func createReport(c *gin.Context) {
	clientID := c.Param("cid")

	var compCount, changeCount int
	db.QueryRow("SELECT COUNT(*) FROM competitors").Scan(&compCount)
	db.QueryRow("SELECT COUNT(*) FROM monitored_changes").Scan(&changeCount)

	content := fmt.Sprintf(`# Competitor Intelligence Report
Generated: %s

## Summary
- Competitors tracked: %d
- Changes detected this period: %d

## Key Findings
- No significant changes detected this period.
- Recommend increasing monitoring frequency for faster detection.

## Recommendations
1. Add more competitors for broader coverage
2. Set up Slack alerts for real-time notifications
3. Schedule weekly report delivery
`, time.Now().Format("2006-01-02 15:04 UTC"), compCount, changeCount)

	rid := uuid.New().String()
	_, err := db.Exec("INSERT INTO reports (id,client_id,content,created_at) VALUES (?,?,?,?)",
		rid, clientID, content, time.Now().Format(time.RFC3339))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"report_id": rid, "content": content})
}

func getChanges(c *gin.Context) {
	competitorID := c.Param("cid")
	rows, err := db.Query("SELECT * FROM monitored_changes WHERE competitor_id=? ORDER BY detected_at DESC", competitorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var changes []gin.H
	for rows.Next() {
		var id, competitorID, changeType, description, detectedAt string
		rows.Scan(&id, &competitorID, &changeType, &description, &detectedAt)
		changes = append(changes, gin.H{
			"id": id, "competitor_id": competitorID, "change_type": changeType,
			"description": description, "detected_at": detectedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"changes": changes})
}

func main() {
	initDB()
	defer db.Close()

	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "*")
		c.Header("Access-Control-Allow-Headers", "*")
		c.Next()
	})

	r.GET("/health", health)
	r.GET("/", root)
	r.POST("/competitors", addCompetitor)
	r.GET("/competitors", listCompetitors)
	r.POST("/clients", addClient)
	r.GET("/clients", listClients)
	r.POST("/reports", createReport)
	r.GET("/competitors/:cid/changes", getChanges)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	r.Run(":" + port)
}
