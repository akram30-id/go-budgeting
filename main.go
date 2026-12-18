package main

import (
	"log"
	"os"
	"strings"
	"time"

	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/config/migrations"
	"api-budgeting.smartcodex.cloud/controllers"
	cashcontroller "api-budgeting.smartcodex.cloud/controllers/cash_controller"
	qjajancontroller "api-budgeting.smartcodex.cloud/controllers/qjajan_controller"
	treasurycontroller "api-budgeting.smartcodex.cloud/controllers/treasury_controller"
	"api-budgeting.smartcodex.cloud/middleware"
	"api-budgeting.smartcodex.cloud/models"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func main() {
	app := fiber.New(fiber.Config{
		// Multipart framing is allowed in addition to the 10 MiB receipt file.
		BodyLimit: 10*1024*1024 + 64*1024,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: strings.Join(config.AllowedOriginDNS(), ","),
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Authorization,Content-Type,X-API-KEY",
	}))

	// connect DB
	config.ConnectPostgres()
	app.Static(config.ProfilePhotoURLPath, config.ProfilePhotoStorageDir())
	// config.DB.AutoMigrate(&models.Item{}, &models.Client{}, &models.Webhook{}, &models.QueueLog{}, &models.ConsumerLog{})
	config.DB.AutoMigrate(
		// &models.DebtVendor{},
		// &models.DebtAccount{},
		// &models.DebtVirtualAccount{},
		// &models.DebtOutstanding{},
		// &models.DebtPayment{},
		&models.DeveloperInfo{},
		&models.Treasury{},
		&models.UserNotification{},
		&migrations.Income{},
		&migrations.IncomeAttachment{},
		&migrations.IncomeCategory{},
		&migrations.ExpenseCategory{},
		&migrations.ExpenseAccount{},
		&migrations.ExpenseBudget{},
		&migrations.Expense{},
		&migrations.ExpenseUploadLog{},
		&migrations.ExpenseUserSubscription{},
	)
	if err := migrations.EnsureUserProfilePhoto(config.DB); err != nil {
		log.Fatal("Failed to migrate users.profile_photo:", err)
	}

	if err := migrations.AddExpiresAt(config.DB); err != nil {
		log.Fatalf("Failed to migrate expires_at: %v", err)
	}
	if err := migrations.MigrateExpenseAccountHistories(config.DB); err != nil {
		log.Fatalf("Failed to migrate expense_account_histories: %v", err)
	}

	// throttling
	appLimiter := limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 30 * time.Second,
	})

	// routes

	// TESTING ENDPOINT
	app.Post("/api-test", appLimiter, controllers.TestPush)

	// WEBOSCKET ENDPOINT HANDLER
	app.Get("/ws/:id", controllers.WSNotificationHandler)

	api := app.Group("/api")

	// api.Post("/register", appLimiter, controllers.Register)
	// api.Post("/login", appLimiter, controllers.Login)
	api.Post("/test-middleware", middleware.ApiAuth, controllers.TestPush)

	api.Post("/login", qjajancontroller.Login)

	// debt := api.Group("/debt")
	// debt.Get("/vendors", middleware.ApiAuth, debtcontroller.ShowListVendors)

	treasury := api.Group("/treasury")
	treasury.Post("/duplicate", middleware.ApiAuth, treasurycontroller.DuplicateTreasury)
	treasury.Get("/members", middleware.ApiAuth, treasurycontroller.ListMembers)
	treasury.Get("/find-users", middleware.ApiAuth, treasurycontroller.FindUsers)
	treasury.Post("/invite-member", middleware.ApiAuth, treasurycontroller.InviteMember)
	treasury.Post("/member-access", middleware.ApiAuth, treasurycontroller.UpdateMemberAccess)
	treasury.Post("/remove-member", middleware.ApiAuth, treasurycontroller.RemoveMember)

	cash := api.Group("/cash")
	cash.Post("/sort-update", middleware.ApiAuth, cashcontroller.UpdateSortController)

	auth := api.Group("/auth")
	auth.Post("/change-password", middleware.ApiAuth, controllers.ChangePassword)

	// NOTIFICATION ENDPOINTS
	notification := api.Group("/notification")
	notification.Get("/current", middleware.ApiAuth, controllers.GetListNotification)
	notification.Post("/accept-invite", middleware.ApiAuth, treasurycontroller.AcceptInvitation)

	// QJAJAN ENDPOINTS
	expense := api.Group("/qjajan")
	expense.Get("/profile/photo", middleware.ApiAuth, qjajancontroller.GetProfilePhoto)
	expense.Put("/profile/photo", middleware.ApiAuth, qjajancontroller.UploadProfilePhoto)
	expense.Delete("/profile/photo", middleware.ApiAuth, qjajancontroller.DeleteProfilePhoto)

	// CATEGORY MODULES
	expense.Get("/categories", middleware.ApiAuth, qjajancontroller.GetListCategories)
	expense.Get("/categories/:id", middleware.ApiAuth, qjajancontroller.GetDetailCategory)
	expense.Post("/categories", middleware.ApiAuth, qjajancontroller.CreateCategory)
	expense.Put("/categories/:id", middleware.ApiAuth, qjajancontroller.UpdateCategory)
	expense.Delete("/categories/:id", middleware.ApiAuth, qjajancontroller.DeleteCategory)

	// ACCOUNT MODULES
	expense.Post("/accounts", middleware.ApiAuth, qjajancontroller.CreateAccount)
	expense.Get("/accounts", middleware.ApiAuth, qjajancontroller.ListAccount)
	expense.Put("/accounts/:id", middleware.ApiAuth, qjajancontroller.UpdateAccount)
	expense.Delete("/accounts/:id", middleware.ApiAuth, qjajancontroller.DeleteAccount)
	expense.Post("/account-transfer", middleware.ApiAuth, qjajancontroller.CreateAccountTransfer)

	// BUDGET MODULES
	expense.Post("/budgets", middleware.ApiAuth, qjajancontroller.CreateBudget)
	expense.Get("/budgets", middleware.ApiAuth, qjajancontroller.ListBudget)
	expense.Get("/budgets/:id", middleware.ApiAuth, qjajancontroller.DetailBudget)
	expense.Put("/budgets/:id", middleware.ApiAuth, qjajancontroller.UpdateBudget)
	expense.Delete("/budgets/:id", middleware.ApiAuth, qjajancontroller.DeleteBudget)

	// EXPENSE MODULES
	expense.Post("/expenses/scan-receipt", middleware.ApiAuth, qjajancontroller.ScanReceipt)
	expense.Post("/expense", middleware.ApiAuth, qjajancontroller.CreateExpense)
	expense.Get("/expense", middleware.ApiAuth, qjajancontroller.ListExpense)
	expense.Get("/expense/:id", middleware.ApiAuth, qjajancontroller.GetDetailExpense)
	expense.Put("/expense/:id", middleware.ApiAuth, qjajancontroller.UpdateExpense)
	expense.Delete("/expense/:id", middleware.ApiAuth, qjajancontroller.DeleteExpense)

	// END OF QJAJAN ENDPOINTS

	app.Listen(":" + os.Getenv("APP_PORT"))
}

func AllowOriginCors(origin string) bool {
	allowed := config.AllowedOriginDNS()
	for _, o := range allowed {
		if o == origin {
			log.Printf("[CORS] Origin allowed: %s", origin)
			return true
		}
	}

	log.Printf("[CORS] Origin rejected: %s", origin)
	return false
}
