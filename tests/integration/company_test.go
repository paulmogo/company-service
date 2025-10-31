package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/paulmogo/company-service/internal/database"
	"github.com/paulmogo/company-service/internal/domain"
	"github.com/paulmogo/company-service/internal/events"
	"github.com/paulmogo/company-service/internal/handler"
	"github.com/paulmogo/company-service/internal/middleware"
	"github.com/paulmogo/company-service/internal/repository"
	"github.com/paulmogo/company-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type CompanyTestSuite struct {
	suite.Suite
	db             *sql.DB
	router         *gin.Engine
	authMiddleware *middleware.AuthMiddleware
	token          string
}

func (suite *CompanyTestSuite) SetupSuite() {
	// Setup test database
	dbConfig := database.Config{
		Host:            "localhost",
		Port:            5432,
		User:            "postgres",
		Password:        "postgres",
		DBName:          "company_db_test",
		SSLMode:         "disable",
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 5 * time.Minute,
	}

	db, err := database.NewConnection(dbConfig)
	if err != nil {
		suite.T().Skip("Database not available for integration tests")
		return
	}

	suite.db = db

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		suite.T().Fatalf("Failed to run migrations: %v", err)
	}

	// Setup dependencies
	companyRepo := repository.NewPostgresCompanyRepository(db)
	producer := events.NewNoOpProducer()
	companyService := service.NewCompanyService(companyRepo, producer)
	companyHandler := handler.NewCompanyHandler(companyService)
	suite.authMiddleware = middleware.NewAuthMiddleware("test-secret-key")
	authHandler := handler.NewAuthHandler(suite.authMiddleware)

	// Setup router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/auth/login", authHandler.Login)

	api := router.Group("/api/v1")
	api.Use(suite.authMiddleware.Authenticate())
	{
		api.POST("/companies", companyHandler.Create)
		api.GET("/companies/:id", companyHandler.GetByID)
		api.PATCH("/companies/:id", companyHandler.Patch)
		api.DELETE("/companies/:id", companyHandler.Delete)
	}

	suite.router = router

	// Generate test token
	token, err := suite.authMiddleware.GenerateToken("test-user", "test@example.com", 24*time.Hour)
	if err != nil {
		suite.T().Fatalf("Failed to generate token: %v", err)
	}
	suite.token = token
}

func (suite *CompanyTestSuite) TearDownSuite() {
	if suite.db != nil {
		suite.db.Close()
	}
}

func (suite *CompanyTestSuite) SetupTest() {
	// Clean up database before each test
	if suite.db != nil {
		_, _ = suite.db.Exec("DELETE FROM companies")
	}
}

func (suite *CompanyTestSuite) TestCreateCompany() {
	desc := "Test company description"
	reqBody := domain.CreateCompanyRequest{
		Name:              "TestCo",
		Description:       &desc,
		AmountOfEmployees: 100,
		Registered:        true,
		Type:              domain.CompanyTypeCorporation,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/companies", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", suite.token))

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response domain.Company
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "TestCo", response.Name)
	assert.Equal(suite.T(), 100, response.AmountOfEmployees)
	assert.True(suite.T(), response.Registered)
	assert.Equal(suite.T(), domain.CompanyTypeCorporation, response.Type)
}

func (suite *CompanyTestSuite) TestCreateCompanyWithoutAuth() {
	desc := "Test company description"
	reqBody := domain.CreateCompanyRequest{
		Name:              "TestCo",
		Description:       &desc,
		AmountOfEmployees: 100,
		Registered:        true,
		Type:              domain.CompanyTypeCorporation,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/companies", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

func (suite *CompanyTestSuite) TestGetCompany() {
	// First create a company
	desc := "Test company"
	company := &domain.Company{
		ID:                uuid.New(),
		Name:              "GetTestCo",
		Description:       &desc,
		AmountOfEmployees: 50,
		Registered:        true,
		Type:              domain.CompanyTypeNonProfit,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	repo := repository.NewPostgresCompanyRepository(suite.db)
	err := repo.Create(nil, company)
	assert.NoError(suite.T(), err)

	// Get the company
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/companies/%s", company.ID), nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", suite.token))

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response domain.Company
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), company.ID, response.ID)
	assert.Equal(suite.T(), "GetTestCo", response.Name)
}

func (suite *CompanyTestSuite) TestPatchCompany() {
	// First create a company
	desc := "Original description"
	company := &domain.Company{
		ID:                uuid.New(),
		Name:              "PatchTestCo",
		Description:       &desc,
		AmountOfEmployees: 50,
		Registered:        false,
		Type:              domain.CompanyTypeCooperative,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	repo := repository.NewPostgresCompanyRepository(suite.db)
	err := repo.Create(nil, company)
	assert.NoError(suite.T(), err)

	// Patch the company
	newEmployees := 75
	newRegistered := true
	patchReq := domain.PatchCompanyRequest{
		AmountOfEmployees: &newEmployees,
		Registered:        &newRegistered,
	}

	body, _ := json.Marshal(patchReq)
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/companies/%s", company.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", suite.token))

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response domain.Company
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 75, response.AmountOfEmployees)
	assert.True(suite.T(), response.Registered)
	assert.Equal(suite.T(), "PatchTestCo", response.Name) // Name should remain unchanged
}

func (suite *CompanyTestSuite) TestDeleteCompany() {
	// First create a company
	desc := "To be deleted"
	company := &domain.Company{
		ID:                uuid.New(),
		Name:              "DeleteTestCo",
		Description:       &desc,
		AmountOfEmployees: 10,
		Registered:        true,
		Type:              domain.CompanyTypeSoleProprietorship,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	repo := repository.NewPostgresCompanyRepository(suite.db)
	err := repo.Create(nil, company)
	assert.NoError(suite.T(), err)

	// Delete the company
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/companies/%s", company.ID), nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", suite.token))

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNoContent, w.Code)

	// Verify it's deleted
	_, err = repo.GetByID(nil, company.ID)
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), domain.ErrNotFound, err)
}

func (suite *CompanyTestSuite) TestCreateDuplicateCompanyName() {
	// Create first company
	desc := "First company"
	company := &domain.Company{
		ID:                uuid.New(),
		Name:              "DuplicateCo",
		Description:       &desc,
		AmountOfEmployees: 10,
		Registered:        true,
		Type:              domain.CompanyTypeCorporation,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	repo := repository.NewPostgresCompanyRepository(suite.db)
	err := repo.Create(nil, company)
	assert.NoError(suite.T(), err)

	// Try to create another with same name
	reqBody := domain.CreateCompanyRequest{
		Name:              "DuplicateCo",
		Description:       &desc,
		AmountOfEmployees: 20,
		Registered:        false,
		Type:              domain.CompanyTypeNonProfit,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/companies", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", suite.token))

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusConflict, w.Code)
}

func TestCompanyTestSuite(t *testing.T) {
	suite.Run(t, new(CompanyTestSuite))
}
