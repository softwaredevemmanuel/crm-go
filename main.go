package main

import (
	"crm-go/config"
	"crm-go/database"
	"crm-go/database/seeds"
	"crm-go/middleware"
	"crm-go/routes"
	"crm-go/utils"
	"flag"
	"github.com/gin-contrib/cors"
	"log"
	"os"
	"time"
	_ "crm-go/docs"

	"github.com/gin-gonic/gin"

	"crm-go/scheduler"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title GO CRM API
// @version 1.0
// @description This is a comprehensive CRM system for course management with authentication and role-based access control.

// @contact.name API Support
// @contact.email support@gocrm.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.


func main() {
	// Migrate to database
	database.MigrateDatabase()
	config.InitCloudinary()

	// Initialize DB connection
	config.ConnectDB()
	db := config.DB

	flutterwaveSecretKey := os.Getenv("FLUTTERWAVE_SECRET_KEY")


	// ✅ Initialize and start the academic session scheduler

	sched := scheduler.NewAcademicSessionScheduler(db)
	sched.Start()

	// Init Google OAuth
	config.InitGoogleOauthConfig()

	// Initialize Gin router
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.SetTrustedProxies(nil) // trust no proxies in dev
	r.Use(middleware.SessionMiddleware())

	// Define allowed origins
	allowedOrigins := map[string]bool{
		"tauri://localhost":                   true,
		"http://localhost:1420":               true,
		"http://localhost:3000":               true,
		"https://hr-app-ecru-nine.vercel.app": true,
		"https://seahorse-app-hp47q.ondigitalocean.app": true,
	}
	r.Use(cors.New(cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "email", "user_id"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
		AllowOriginFunc: func(origin string) bool {
			if allowedOrigins[origin] {
				log.Printf("✅ Allowed: %s", origin)
				return true
			} else {
				log.Printf("❌ Denied: %s", origin)

				return false
			}

		},
	}))

	// ✅ Swagger documentation route
	//r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Home route
	// @Summary Welcome endpoint
	// @Description Returns a welcome message
	// @Tags General
	// @Produce json
	// @Success 200 {object} map[string]interface{}
	// @Router / [get]
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to GO CRM 🚀. For Swagger Documentation, visit: http://localhost:8080/swagger/index.html#",
		})
	})

	
	// Register all routes
	routes.AuthRoutes(&r.RouterGroup, config.DB)
	routes.CourseRoutes(r)
	routes.AdminRoutes(r)
	routes.CategoryRoutes(r)
	routes.CourseProductRoutes(r)
	routes.CourseCategoryRoutes(r)
	routes.ProductRoutes(r)
	routes.AnnouncementRoutes(r)
	routes.CourseMaterialRoutes(r)
	routes.SubjectRoutes(&r.RouterGroup, config.DB)
	routes.ClassGradeRoutes(r, config.DB)
	routes.DepartmentRoutes(&r.RouterGroup, config.DB)
	routes.ArmRoutes(&r.RouterGroup, config.DB)
	routes.GuardianRoutes(&r.RouterGroup, config.DB)
	routes.UserRoutes(&r.RouterGroup, config.DB)
	routes.AddressRoutes(&r.RouterGroup, config.DB)
	routes.AcademicSessionRoutes(&r.RouterGroup, config.DB)
	routes.GradeSubjectRoutes(&r.RouterGroup, config.DB)
	routes.StudentEnrollmentRoutes(&r.RouterGroup, config.DB)
	routes.NotificationRoutes(&r.RouterGroup, config.DB)
	routes.PushRoutes(&r.RouterGroup, config.DB)
	routes.TeacherSubjectAssignmentRoutes(&r.RouterGroup, config.DB)
	routes.ArmClassTeacherRoutes(&r.RouterGroup, config.DB)
	routes.TermRoutes(&r.RouterGroup, config.DB)
	routes.SchemeOfWorkRoutes(&r.RouterGroup, config.DB)
	routes.ModuleRoutes(&r.RouterGroup, config.DB)
	routes.TopicRoutes(&r.RouterGroup, config.DB)
	routes.LessonRoutes(&r.RouterGroup, config.DB)
	routes.LessonReportRoutes(&r.RouterGroup, config.DB)
	routes.ObjectiveQuestionRoutes(&r.RouterGroup, config.DB)
	routes.ObjectiveQuestionAnswersRoutes(&r.RouterGroup, config.DB)
	routes.InventorySectionRoutes(&r.RouterGroup, config.DB)
	routes.InventoryItemRoutes(&r.RouterGroup, config.DB)
	routes.InventoryRequestRoutes(&r.RouterGroup, config.DB)
	routes.InventoryTransactionRoutes(&r.RouterGroup, config.DB)
	routes.InventoryAuditRoutes(&r.RouterGroup, config.DB)
	routes.UploadRoutes(&r.RouterGroup, config.DB)
	routes.WalletRoutes(&r.RouterGroup, config.DB, flutterwaveSecretKey)
	routes.NewsletterRoutes(&r.RouterGroup, config.DB, utils.EmailService{}, middleware.AuthMiddleware())
	routes.NewsletterCampaignRoutes(&r.RouterGroup, config.DB, utils.EmailService{}, middleware.AuthMiddleware())
	routes.InvoiceItemRoutes(&r.RouterGroup, config.DB)
	routes.InvoiceRoutes(&r.RouterGroup, config.DB)
	routes.PaymentRoutes(&r.RouterGroup, config.DB)
	routes.UpskillProgramRoutes(&r.RouterGroup, config.DB)
	routes.UpskillEnrollmentRoutes(&r.RouterGroup, config.DB)
	routes.BeneficiaryRoutes(&r.RouterGroup, config.DB)
	routes.CardPaymentRoutes(&r.RouterGroup, config.DB)


	// Example curl command to clear DB (replace with your server address):
	// curl -X DELETE "http://localhost:8080/admin/clear-db" \
	//      -H "Content-Type: application/json" \
	//      -d '{"password":"mypassword"}'
	routes.AdminDangerRoutes(r)

	// Protected routes
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())

	// Only logged-in users
	// @Summary Get user profile
	// @Description Get authenticated user's profile information
	// @Tags User
	// @Security BearerAuth
	// @Produce json
	// @Success 200 {object} map[string]interface{}
	// @Failure 401 {object} map[string]interface{}
	// @Router /api/profile [get]
	protected.GET("/profile", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		role, _ := c.Get("role")

		c.JSON(200, gin.H{
			"message": "This is your profile",
			"user_id": userID,
			"role":    role,
		})
	})



	// @Summary Student endpoint
	// @Description Endpoint accessible only to students
	// @Tags User
	// @Security BearerAuth
	// @Produce json
	// @Success 200 {object} map[string]interface{}
	// @Failure 401 {object} map[string]interface{}
	// @Failure 403 {object} map[string]interface{}
	// @Router /api/student [get]
	protected.GET("/student", middleware.RoleMiddleware("student"), func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Welcome Student!"})
	})

	// Add a flag to run seeder
	seed := flag.Bool("seed", false, "Run database seeder")
	flag.Parse()

	if *seed {
		seeds.SeedCourses()
		seeds.SeedUsers()
		seeds.SeedCategories()
		seeds.SeedCourseCategories()
		seeds.SeedCourseProductsTable()
		seeds.SeedProducts()
		seeds.SeedAnnouncements()
		seeds.SeedCourseMaterials()
		seeds.SeedAcademicSessions()
		seeds.SeedClassGrades()
		seeds.SeedArms()
		seeds.SeedDepartments()
		seeds.SeedSubjects()
		seeds.SeedTerm()
		seeds.SeedSchemesOfWork()
		seeds.SeedModules()
		seeds.SeedTopics()
		seeds.SeedLessons()

		return
	}

	SetupSwagger(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // local default
	}

	log.Printf("Server starting on port %s", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

func SetupSwagger(r *gin.Engine) {
	// Serve generated Swagger specification
	r.StaticFile("/swagger-spec.json", "./docs/swagger.json")

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerFiles.Handler,
		ginSwagger.URL("/swagger-spec.json"),
		ginSwagger.DefaultModelsExpandDepth(-1),
		ginSwagger.PersistAuthorization(true),
	))
}