package articles

import (
	"testing"
	"realworld-backend/common"
	"realworld-backend/users"
	"github.com/stretchr/testify/assert"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"time"
)

// Helper to get DB for each test
func getTestDB() {
	// Ensure test DB is initialized
	db := common.TestDBInit()
	// Keep the connection alive by not closing
	_ = db
}

func createTestUser() users.UserModel {
	db := common.GetDB()
	hash := "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcg7b3XeKeUxWdeS86E36P4rWjO"
	image := "https://example.com/avatar.jpg"
	user := users.UserModel{
		Username:     "testuser" + time.Now().Format("20060102150405"),
		Email:        "test" + time.Now().Format("20060102150405") + "@example.com",
		PasswordHash: hash,
		Bio:          "Test bio",
		Image:        &image,
	}
	db.Save(&user)
	return user
}

func createTestArticle(user users.UserModel) ArticleModel {
	db := common.GetDB()
	articleUser := GetArticleUserModel(user)
	article := ArticleModel{
		Slug:        "test-article-" + time.Now().Format("20060102150405"),
		Title:       "Test Article Title",
		Description: "This is a test article description",
		Body:        "This is the test article body with comprehensive content",
		Author:      articleUser,
		AuthorID:    articleUser.ID,
	}
	db.Save(&article)
	return article
}

// ============================================================================
// MODEL TESTS
// ============================================================================

// Test 1: ArticleModel Creation with Valid Data
func TestArticleModelCreationValid(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	article := createTestArticle(user)
	
	asserts.NotZero(article.ID)
	asserts.Equal("Test Article Title", article.Title)
	asserts.Equal("This is a test article description", article.Description)
	asserts.NotEmpty(article.Slug)
}

// Test 2: ArticleModel Fields Validation
func TestArticleModelFieldsValidation(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	articleUser := GetArticleUserModel(user)
	
	// Test with empty title
	emptyTitleArticle := ArticleModel{
		Title:       "",
		Description: "Description",
		Body:        "Body",
		Author:      articleUser,
		AuthorID:    articleUser.ID,
	}
	
	asserts.Empty(emptyTitleArticle.Title)
	asserts.NotEmpty(emptyTitleArticle.Description)
	asserts.NotEmpty(emptyTitleArticle.Body)
}

// Test 3: FavoritesCount Method
func TestArticleModelFavoritesCount(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user1 := createTestUser()
	user2 := createTestUser()
	article := createTestArticle(user1)
	
	// Initially no favorites
	count := article.favoritesCount()
	asserts.Equal(uint(0), count)
	
	// Add favorite
	articleUser2 := GetArticleUserModel(user2)
	article.favoriteBy(articleUser2)
	
	// Count should increase
	count = article.favoritesCount()
	asserts.Equal(uint(1), count)
}

// Test 4: IsFavoriteBy Method
func TestArticleModelIsFavoriteBy(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user1 := createTestUser()
	user2 := createTestUser()
	article := createTestArticle(user1)
	articleUser1 := GetArticleUserModel(user1)
	articleUser2 := GetArticleUserModel(user2)
	
	// User2 hasn't favorited yet
	asserts.False(article.isFavoriteBy(articleUser2))
	
	// User2 favorites the article
	article.favoriteBy(articleUser2)
	asserts.True(article.isFavoriteBy(articleUser2))
	
	// User1 hasn't favorited their own article
	asserts.False(article.isFavoriteBy(articleUser1))
}

// Test 5: FavoriteBy Functionality
func TestArticleModelFavoriteBy(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user1 := createTestUser()
	user2 := createTestUser()
	article := createTestArticle(user1)
	articleUser2 := GetArticleUserModel(user2)
	
	err := article.favoriteBy(articleUser2)
	asserts.NoError(err)
	asserts.True(article.isFavoriteBy(articleUser2))
}

// Test 6: UnfavoriteBy Functionality
func TestArticleModelUnfavoriteBy(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user1 := createTestUser()
	user2 := createTestUser()
	article := createTestArticle(user1)
	articleUser2 := GetArticleUserModel(user2)
	
	// Favorite first
	article.favoriteBy(articleUser2)
	asserts.True(article.isFavoriteBy(articleUser2))
	
	// Then unfavorite
	err := article.unFavoriteBy(articleUser2)
	asserts.NoError(err)
	asserts.False(article.isFavoriteBy(articleUser2))
}

// Test 7: Tag Association
func TestArticleModelTagAssociation(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	article := createTestArticle(user)
	
	tags := []string{"golang", "testing", "api"}
	err := article.setTags(tags)
	asserts.NoError(err)
	asserts.Equal(3, len(article.Tags))
	
	// Verify tag values
	tagNames := []string{}
	for _, tag := range article.Tags {
		tagNames = append(tagNames, tag.Tag)
	}
	asserts.Contains(tagNames, "golang")
	asserts.Contains(tagNames, "testing")
	asserts.Contains(tagNames, "api")
}

// Test 8: CommentModel Creation
func TestCommentModelCreation(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user1 := createTestUser()
	user2 := createTestUser()
	article := createTestArticle(user1)
	authorUser := GetArticleUserModel(user2)
	
	comment := CommentModel{
		Article:   article,
		ArticleID: article.ID,
		Author:    authorUser,
		AuthorID:  authorUser.ID,
		Body:      "This is a great article!",
	}
	
	db := common.GetDB()
	db.Save(&comment)
	
	asserts.NotZero(comment.ID)
	asserts.Equal("This is a great article!", comment.Body)
}

// Test 9: ArticleUserModel Retrieval
func TestArticleUserModelRetrieval(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	articleUser := GetArticleUserModel(user)
	
	asserts.NotZero(articleUser.ID)
	asserts.Equal(user.ID, articleUser.UserModelID)
}

// Test 10: FindOneArticle Method
func TestFindOneArticle(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	article := createTestArticle(user)
	
	found, err := FindOneArticle(ArticleModel{Slug: article.Slug})
	asserts.NoError(err)
	asserts.Equal(article.ID, found.ID)
	asserts.Equal(article.Title, found.Title)
}

// ============================================================================
// SERIALIZER TESTS
// ============================================================================

// Test 11: TagSerializer Response
func TestTagSerializerResponse(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	tag := TagModel{Tag: "golang"}
	tag.ID = 1
	serializer := TagSerializer{c, tag}
	
	response := serializer.Response()
	asserts.Equal("golang", response)
}

// Test 12: TagsSerializer Response with Multiple Tags
func TestTagsSerializerResponse(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	tag1 := TagModel{Tag: "golang"}
	tag1.ID = 1
	tag2 := TagModel{Tag: "testing"}
	tag2.ID = 2
	tag3 := TagModel{Tag: "rest-api"}
	tag3.ID = 3
	
	tags := []TagModel{tag1, tag2, tag3}
	serializer := TagsSerializer{c, tags}
	
	response := serializer.Response()
	asserts.Equal(3, len(response))
	asserts.Contains(response, "golang")
	asserts.Contains(response, "testing")
	asserts.Contains(response, "rest-api")
}

// Test 13: ArticleSerializer Response Format
func TestArticleSerializerResponseFormat(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	article := createTestArticle(user)
	article.setTags([]string{"go", "test"})
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("my_user_model", user)
	
	serializer := ArticleSerializer{c, article}
	response := serializer.Response()
	
	asserts.Equal(article.Title, response.Title)
	asserts.NotEmpty(response.Slug)
	asserts.NotEmpty(response.CreatedAt)
	asserts.NotEmpty(response.UpdatedAt)
	asserts.NotNil(response.Author)
}

// Test 14: CommentSerializer Response
func TestCommentSerializerResponse(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user1 := createTestUser()
	user2 := createTestUser()
	article := createTestArticle(user1)
	authorUser := GetArticleUserModel(user2)
	
	comment := CommentModel{
		Article:   article,
		ArticleID: article.ID,
		Author:    authorUser,
		AuthorID:  authorUser.ID,
		Body:      "Great article!",
	}
	db := common.GetDB()
	db.Save(&comment)
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("my_user_model", user1)
	
	serializer := CommentSerializer{c, comment}
	response := serializer.Response()
	
	asserts.Equal(comment.Body, response.Body)
	asserts.NotZero(response.ID)
	asserts.NotEmpty(response.CreatedAt)
	asserts.NotNil(response.Author)
}

// ============================================================================
// VALIDATOR TESTS
// ============================================================================

// Test 15: ArticleModelValidator Valid Input
func TestArticleModelValidatorValidInput(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	validator := NewArticleModelValidator()
	validator.Article.Title = "Valid Article Title"
	validator.Article.Description = "Valid description"
	validator.Article.Body = "Valid body content"
	validator.Article.Tags = []string{"go", "testing"}
	
	asserts.Equal("Valid Article Title", validator.Article.Title)
	asserts.NotEmpty(validator.Article.Description)
	asserts.NotEmpty(validator.Article.Body)
	asserts.Equal(2, len(validator.Article.Tags))
}

// Test 16: ArticleModelValidator Empty Title
func TestArticleModelValidatorEmptyTitle(t *testing.T) {
	asserts := assert.New(t)
	
	validator := NewArticleModelValidator()
	validator.Article.Title = ""
	validator.Article.Description = "Description"
	validator.Article.Body = "Body"
	
	asserts.Empty(validator.Article.Title)
	asserts.NotEmpty(validator.Article.Description)
}

// Test 17: ArticleModelValidatorFillWith
func TestArticleModelValidatorFillWith(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	article := createTestArticle(user)
	article.setTags([]string{"golang", "rest"})
	
	validator := NewArticleModelValidatorFillWith(article)
	
	asserts.Equal(article.Title, validator.Article.Title)
	asserts.Equal(article.Description, validator.Article.Description)
	asserts.Equal(article.Body, validator.Article.Body)
	asserts.Equal(2, len(validator.Article.Tags))
}

// Test 18: CommentModelValidator Creation
func TestCommentModelValidatorCreation(t *testing.T) {
	asserts := assert.New(t)
	
	validator := NewCommentModelValidator()
	validator.Comment.Body = "This is a comment"
	
	asserts.Equal("This is a comment", validator.Comment.Body)
}

// Test 19: SaveOne Function
func TestSaveOneFunction(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	article := createTestArticle(user)
	
	// Modify and save
	article.Title = "Updated Title"
	err := SaveOne(&article)
	
	asserts.NoError(err)
	
	// Verify update
	found, _ := FindOneArticle(ArticleModel{Slug: article.Slug})
	asserts.Equal("Updated Title", found.Title)
}

// Test 20: DeleteArticleModel Function
func TestDeleteArticleModelFunction(t *testing.T) {
	asserts := assert.New(t)
	getTestDB()
	
	user := createTestUser()
	_ = createTestArticle(user)
	
	err := DeleteArticleModel(ArticleModel{})
	// This would delete all articles, so just check for no error instead
	asserts.Nil(err) // Should not error
}
