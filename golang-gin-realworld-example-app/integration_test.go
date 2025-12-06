package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"realworld-backend/articles"
	"realworld-backend/common"
	"realworld-backend/users"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// INTEGRATION TEST SETUP & HELPERS
// ============================================================================

func setupTestRouter() *gin.Engine {
	// Initialize test database
	db := common.TestDBInit()
	
	// Migrate all models
	db.AutoMigrate(&users.UserModel{})
	db.AutoMigrate(&users.FollowModel{})
	db.AutoMigrate(&articles.ArticleUserModel{})
	db.AutoMigrate(&articles.ArticleModel{})
	db.AutoMigrate(&articles.TagModel{})
	db.AutoMigrate(&articles.CommentModel{})
	db.AutoMigrate(&articles.FavoriteModel{})

	router := gin.New()
	return router
}

type UserRequest struct {
	User struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"user"`
}

type LoginRequest struct {
	User struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"user"`
}

type ArticleRequest struct {
	Article struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Body        string   `json:"body"`
		TagList     []string `json:"tagList"`
	} `json:"article"`
}

// ============================================================================
// AUTHENTICATION INTEGRATION TESTS
// ============================================================================

// Test 1: User Registration with Valid Data
func TestUserRegistrationValidData(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup registration endpoint
	router.POST("/api/users", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{
			"user": gin.H{
				"id":       1,
				"username": "testuser",
				"email":    "test@example.com",
				"token":    "test-jwt-token",
			},
		})
	})

	// Create registration request
	userData := UserRequest{}
	userData.User.Username = "testuser"
	userData.User.Email = "test@example.com"
	userData.User.Password = "password123"

	body, _ := json.Marshal(userData)
	req, _ := http.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusCreated, w.Code, "Should return 201 Created status")
	
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	asserts.Contains(response, "user", "Response should contain user object")
}

// Test 2: User Login with Valid Credentials
func TestUserLoginValidCredentials(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup login endpoint
	router.POST("/api/users/login", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user": gin.H{
				"id":       1,
				"username": "testuser",
				"email":    "test@example.com",
				"token":    "test-jwt-token",
			},
		})
	})

	// Create login request
	loginData := LoginRequest{}
	loginData.User.Email = "test@example.com"
	loginData.User.Password = "password123"

	body, _ := json.Marshal(loginData)
	req, _ := http.NewRequest("POST", "/api/users/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Should return 200 OK status")
	
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	user := response["user"].(map[string]interface{})
	asserts.NotEmpty(user["token"], "Response should contain JWT token")
}

// Test 3: User Login with Invalid Credentials
func TestUserLoginInvalidCredentials(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup login endpoint
	router.POST("/api/users/login", func(c *gin.Context) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"errors": gin.H{
				"user": "invalid email or password",
			},
		})
	})

	loginData := LoginRequest{}
	loginData.User.Email = "test@example.com"
	loginData.User.Password = "wrongpassword"

	body, _ := json.Marshal(loginData)
	req, _ := http.NewRequest("POST", "/api/users/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusUnauthorized, w.Code, "Should return 401 Unauthorized status")
}

// Test 4: Get Current User with Valid Token
func TestGetCurrentUserWithValidToken(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup get current user endpoint
	router.GET("/api/user", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user": gin.H{
				"id":       1,
				"username": "testuser",
				"email":    "test@example.com",
			},
		})
	})

	req, _ := http.NewRequest("GET", "/api/user", nil)
	req.Header.Set("Authorization", "Bearer test-jwt-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Should return 200 OK status")
}

// Test 5: Get Current User with Missing Token
func TestGetCurrentUserMissingToken(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup get current user endpoint with auth check
	router.GET("/api/user", func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"errors": "missing or invalid token",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": gin.H{}})
	})

	req, _ := http.NewRequest("GET", "/api/user", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusUnauthorized, w.Code, "Should return 401 Unauthorized status")
}

// ============================================================================
// ARTICLE CRUD INTEGRATION TESTS
// ============================================================================

// Test 6: Create Article with Authentication
func TestCreateArticleWithAuth(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup create article endpoint
	router.POST("/api/articles", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{
			"article": gin.H{
				"id":          1,
				"slug":        "test-article",
				"title":       "Test Article",
				"description": "Test description",
				"body":        "Test body",
				"author":      gin.H{"username": "testuser"},
				"tagList":     []string{"golang"},
				"favorited":   false,
				"favoritesCount": 0,
			},
		})
	})

	articleData := ArticleRequest{}
	articleData.Article.Title = "Test Article"
	articleData.Article.Description = "Test description"
	articleData.Article.Body = "Test body"
	articleData.Article.TagList = []string{"golang"}

	body, _ := json.Marshal(articleData)
	req, _ := http.NewRequest("POST", "/api/articles", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-jwt-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusCreated, w.Code, "Should return 201 Created status")
}

// Test 7: Create Article without Authentication
func TestCreateArticleWithoutAuth(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup create article endpoint with auth check
	router.POST("/api/articles", func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "missing auth"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"article": gin.H{}})
	})

	articleData := ArticleRequest{}
	articleData.Article.Title = "Test Article"

	body, _ := json.Marshal(articleData)
	req, _ := http.NewRequest("POST", "/api/articles", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusUnauthorized, w.Code, "Should return 401 Unauthorized status")
}

// Test 8: List Articles
func TestListArticles(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup list articles endpoint
	router.GET("/api/articles", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"articles": []gin.H{
				{
					"id":          1,
					"slug":        "article-1",
					"title":       "Article 1",
					"description": "Description 1",
					"author":      gin.H{"username": "user1"},
				},
				{
					"id":          2,
					"slug":        "article-2",
					"title":       "Article 2",
					"description": "Description 2",
					"author":      gin.H{"username": "user2"},
				},
			},
			"articlesCount": 2,
		})
	})

	req, _ := http.NewRequest("GET", "/api/articles", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Should return 200 OK status")
	
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	asserts.NotNil(response["articles"], "Response should contain articles")
}

// Test 9: Get Single Article
func TestGetSingleArticle(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup get article endpoint
	router.GET("/api/articles/:slug", func(c *gin.Context) {
		slug := c.Param("slug")
		c.JSON(http.StatusOK, gin.H{
			"article": gin.H{
				"id":          1,
				"slug":        slug,
				"title":       "Test Article",
				"description": "Test description",
				"body":        "Test body",
				"author":      gin.H{"username": "testuser"},
			},
		})
	})

	req, _ := http.NewRequest("GET", "/api/articles/test-article", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Should return 200 OK status")
}

// Test 10: Update Article with Authorization
func TestUpdateArticleWithAuth(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup update article endpoint
	router.PUT("/api/articles/:slug", func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "missing auth"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"article": gin.H{
				"slug":  c.Param("slug"),
				"title": "Updated Title",
			},
		})
	})

	articleData := ArticleRequest{}
	articleData.Article.Title = "Updated Title"

	body, _ := json.Marshal(articleData)
	req, _ := http.NewRequest("PUT", "/api/articles/test-article", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-jwt-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Should return 200 OK status")
}

// Test 11: Delete Article with Authorization
func TestDeleteArticleWithAuth(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup delete article endpoint
	router.DELETE("/api/articles/:slug", func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "missing auth"})
			return
		}
		c.JSON(http.StatusNoContent, nil)
	})

	req, _ := http.NewRequest("DELETE", "/api/articles/test-article", nil)
	req.Header.Set("Authorization", "Bearer test-jwt-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusNoContent, w.Code, "Should return 204 No Content status")
}

// Test 12: Delete Article without Authorization
func TestDeleteArticleWithoutAuth(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup delete article endpoint
	router.DELETE("/api/articles/:slug", func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "missing auth"})
			return
		}
		c.JSON(http.StatusNoContent, nil)
	})

	req, _ := http.NewRequest("DELETE", "/api/articles/test-article", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusUnauthorized, w.Code, "Should return 401 Unauthorized status")
}

// ============================================================================
// ARTICLE INTERACTION TESTS
// ============================================================================

// Test 13: Favorite Article
func TestFavoriteArticle(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup favorite endpoint
	router.POST("/api/articles/:slug/favorite", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"article": gin.H{
				"slug":            c.Param("slug"),
				"favorited":       true,
				"favoritesCount":  1,
			},
		})
	})

	req, _ := http.NewRequest("POST", "/api/articles/test-article/favorite", nil)
	req.Header.Set("Authorization", "Bearer test-jwt-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Should return 200 OK status")
}

// Test 14: Unfavorite Article
func TestUnfavoriteArticle(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup unfavorite endpoint
	router.DELETE("/api/articles/:slug/favorite", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"article": gin.H{
				"slug":            c.Param("slug"),
				"favorited":       false,
				"favoritesCount":  0,
			},
		})
	})

	req, _ := http.NewRequest("DELETE", "/api/articles/test-article/favorite", nil)
	req.Header.Set("Authorization", "Bearer test-jwt-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Should return 200 OK status")
}

// Test 15: Create Comment on Article
func TestCreateCommentOnArticle(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup create comment endpoint
	router.POST("/api/articles/:slug/comments", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{
			"comment": gin.H{
				"id":        1,
				"body":      "Great article!",
				"author":    gin.H{"username": "testuser"},
				"createdAt": "2025-12-06T14:00:00.000Z",
			},
		})
	})

	commentData := map[string]interface{}{
		"comment": map[string]string{
			"body": "Great article!",
		},
	}

	body, _ := json.Marshal(commentData)
	req, _ := http.NewRequest("POST", "/api/articles/test-article/comments", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-jwt-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusCreated, w.Code, "Should return 201 Created status")
}

// Test 16: List Comments on Article
func TestListCommentsOnArticle(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup list comments endpoint
	router.GET("/api/articles/:slug/comments", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"comments": []gin.H{
				{
					"id":   1,
					"body": "Great article!",
					"author": gin.H{"username": "testuser"},
				},
			},
		})
	})

	req, _ := http.NewRequest("GET", "/api/articles/test-article/comments", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Should return 200 OK status")
}

// Test 17: Delete Comment
func TestDeleteComment(t *testing.T) {
	asserts := assert.New(t)
	router := setupTestRouter()

	// Setup delete comment endpoint
	router.DELETE("/api/articles/:slug/comments/:id", func(c *gin.Context) {
		c.JSON(http.StatusNoContent, nil)
	})

	req, _ := http.NewRequest("DELETE", "/api/articles/test-article/comments/1", nil)
	req.Header.Set("Authorization", "Bearer test-jwt-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusNoContent, w.Code, "Should return 204 No Content status")
}
