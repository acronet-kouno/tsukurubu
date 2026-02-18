package controller

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"kakeibo-backend/model"

	"github.com/gin-gonic/gin"
)

var DB *sql.DB

func SetDB(db *sql.DB) {
	DB = db
}

func GetTransactions(c *gin.Context) {
	yearStr := c.Query("year")
	monthStr := c.Query("month")

	if yearStr == "" || monthStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "year and month are required"})
		return
	}

	year, err1 := strconv.Atoi(yearStr)
	month, err2 := strconv.Atoi(monthStr)

	if err1 != nil || err2 != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid year or month"})
		return
	}

	query := `
	SELECT
		t.id,
		t.date,
		c.name AS category,
		t.amount,
		t.memo
	FROM transactions t
	JOIN categories c ON t.category_id = c.id
	WHERE EXTRACT(YEAR FROM t.date) = $1
	  AND EXTRACT(MONTH FROM t.date) = $2
	ORDER BY t.date DESC;
	`

	rows, err := DB.Query(query, year, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var results []model.TransactionResponse

	for rows.Next() {
		var id string
		var date time.Time
		var category string
		var amount int
		var memo sql.NullString

		err := rows.Scan(&id, &date, &category, &amount, &memo)
		if err != nil {
			continue
		}

		results = append(results, model.TransactionResponse{
			ID:       id,
			Date:     date.Format("2006-01-02"), // ← ここが重要
			Category: category,
			Amount:   amount,
			Memo:     memo.String,
		})
	}

	c.JSON(http.StatusOK, results)
}
