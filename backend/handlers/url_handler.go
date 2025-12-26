package handlers

import (
	"context"
	"net/http"
	"os"
	"strings"

	"url-shortener/database"
	"url-shortener/models"
	"url-shortener/utils"

	"github.com/gin-gonic/gin"
)

func getBaseURL() string {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	return baseURL
}

// CreateShortURL creates a new short URL
func CreateShortURL(c *gin.Context) {
	var req models.CreateURLRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Validate URL
	url := strings.TrimSpace(req.URL)
	if url == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required"})
		return
	}

	// Add http:// if not present
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	// Generate short code
	shortCode, err := utils.GenerateShortCode(6)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate short code"})
		return
	}

	// Insert into database
	query := `INSERT INTO urls (short_code, original_url) VALUES ($1, $2) RETURNING id`
	var id int
	err = database.DB.QueryRow(context.Background(), query, shortCode, url).Scan(&id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create short URL"})
		return
	}

	response := models.CreateURLResponse{
		ShortURL:    getBaseURL() + "/" + shortCode,
		ShortCode:   shortCode,
		OriginalURL: url,
	}

	c.JSON(http.StatusCreated, response)
}

// RedirectURL redirects to the original URL
func RedirectURL(c *gin.Context) {
	shortCode := c.Param("code")

	// Get the original URL
	var originalURL string
	query := `SELECT original_url FROM urls WHERE short_code = $1`
	err := database.DB.QueryRow(context.Background(), query, shortCode).Scan(&originalURL)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	// Increment clicks
	updateQuery := `UPDATE urls SET clicks = clicks + 1, updated_at = CURRENT_TIMESTAMP WHERE short_code = $1`
	database.DB.Exec(context.Background(), updateQuery, shortCode)

	c.Redirect(http.StatusMovedPermanently, originalURL)
}

// GetURLStats returns statistics for a short URL
func GetURLStats(c *gin.Context) {
	shortCode := c.Param("code")

	var url models.URL
	query := `SELECT id, short_code, original_url, clicks, created_at FROM urls WHERE short_code = $1`
	err := database.DB.QueryRow(context.Background(), query, shortCode).Scan(
		&url.ID, &url.ShortCode, &url.OriginalURL, &url.Clicks, &url.CreatedAt,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	stats := models.URLStats{
		ID:          url.ID,
		ShortCode:   url.ShortCode,
		ShortURL:    getBaseURL() + "/" + url.ShortCode,
		OriginalURL: url.OriginalURL,
		Clicks:      url.Clicks,
		CreatedAt:   url.CreatedAt,
	}

	c.JSON(http.StatusOK, stats)
}

// GetAllURLs returns all URLs
func GetAllURLs(c *gin.Context) {
	query := `SELECT id, short_code, original_url, clicks, created_at FROM urls ORDER BY created_at DESC`
	rows, err := database.DB.Query(context.Background(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch URLs"})
		return
	}
	defer rows.Close()

	var urls []models.URLStats
	for rows.Next() {
		var url models.URL
		err := rows.Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.Clicks, &url.CreatedAt)
		if err != nil {
			continue
		}
		urls = append(urls, models.URLStats{
			ID:          url.ID,
			ShortCode:   url.ShortCode,
			ShortURL:    getBaseURL() + "/" + url.ShortCode,
			OriginalURL: url.OriginalURL,
			Clicks:      url.Clicks,
			CreatedAt:   url.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, urls)
}

// DeleteURL deletes a short URL
func DeleteURL(c *gin.Context) {
	shortCode := c.Param("code")

	query := `DELETE FROM urls WHERE short_code = $1`
	result, err := database.DB.Exec(context.Background(), query, shortCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete URL"})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "URL deleted successfully"})
}
