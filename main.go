package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
	"github.com/rnikrozoft/pramool-backoffice-core/handler"
	"github.com/rnikrozoft/pramool-backoffice-core/internal/nationalid"
	"github.com/rnikrozoft/pramool-backoffice-core/internal/walletclient"
	"github.com/rnikrozoft/pramool-backoffice-core/middleware"
	"github.com/rnikrozoft/pramool-backoffice-core/repository"
	"github.com/rnikrozoft/pramool-backoffice-core/service"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func main() {
	_ = godotenv.Load()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			if err := runMigrateCommand(); err != nil {
				panic(err)
			}
			return
		case "rollback":
			if err := runRollbackCommand(); err != nil {
				panic(err)
			}
			return
		}
	}

	runServer()
}

func runServer() {
	jwtSecret := strings.TrimSpace(os.Getenv("ADMIN_JWT_SECRET"))
	if jwtSecret == "" {
		jwtSecret = strings.TrimSpace(os.Getenv("JWT_SECRET"))
	}
	if jwtSecret == "" {
		panic("set ADMIN_JWT_SECRET or JWT_SECRET")
	}

	key := strings.TrimSpace(os.Getenv("NATIONAL_ID_ENCRYPTION_KEY"))
	if key == "" {
		if err := nationalid.InitFromBase64Key("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="); err != nil {
			panic(err)
		}
	} else if err := nationalid.InitFromBase64Key(key); err != nil {
		panic(err)
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "3104"
	}

	db, err := openDB()
	if err != nil {
		panic(err)
	}
	defer db.Close()

	repo := repository.New(db)
	walletClient := walletclient.New(
		os.Getenv("WALLET_SERVICE_URL"),
		os.Getenv("INTERNAL_API_SECRET"),
	)
	svc := service.New(repo, jwtSecret, walletClient)
	h := handler.New(svc)
	auth := middleware.AdminAuth{JWTSecret: jwtSecret}

	app := fiber.New(fiber.Config{AppName: "pramool-backoffice-core"})
	corsOrigins := strings.TrimSpace(os.Getenv("CORS_ALLOW_ORIGINS"))
	if corsOrigins == "" {
		corsOrigins = "http://localhost:3010,http://localhost:3000"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowOriginsFunc: corsAllowDevLAN,
		AllowCredentials: true,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, Cookie",
	}))

	app.Get("/health", h.Health)
	app.Get("/categories", h.PublicCategories)
	app.Get("/announcements", h.PublicAnnouncements)
	app.Get("/listing-settings", h.PublicListingSettings)

	app.Post("/admin/bootstrap", h.Bootstrap)
	app.Post("/admin/login", h.Login)
	app.Post("/admin/logout", h.Logout)

	admin := app.Group("/admin", auth.RequireAdmin)
	admin.Get("/me", h.Me)
	admin.Get("/dashboard/stats", h.DashboardStats)
	admin.Get("/analytics/user-registrations", h.UserRegistrationStats)
	admin.Get("/money-flow/summary", h.MoneyFlowSummary)
	admin.Get("/money-flow/monthly-report", h.MoneyFlowMonthlyReport)
	admin.Get("/money-flow", h.ListMoneyFlow)
	admin.Get("/users", h.ListUsers)
	admin.Get("/users/:id/transactions", h.ListUserTransactions)
	admin.Get("/users/:id", h.GetUser)
	admin.Post("/users/:id/reveal-sensitive", h.RevealUserSensitive)
	admin.Get("/users/:id/deletion-readiness", h.GetAccountDeletionReadiness)
	admin.Post("/users/:id/execute-deletion", h.ExecuteAccountDeletion)
	admin.Post("/users/:id/suspend", h.SuspendUser)
	admin.Post("/users/:id/unsuspend", h.UnsuspendUser)
	admin.Get("/auctions", h.ListAuctions)
	admin.Post("/auctions/:id/remove", h.AdminRemoveActiveAuction)
	admin.Get("/shipments/:id", h.GetShipment)
	admin.Patch("/shipments/:id", h.UpdateShipment)
	admin.Get("/categories", h.ListCategories)
	admin.Post("/categories", h.CreateCategory)
	admin.Patch("/categories/:id", h.UpdateCategory)
	admin.Delete("/categories/:id", h.DeleteCategory)
	admin.Get("/platform/revenue", h.PlatformRevenue)
	admin.Post("/platform/withdraw", h.PlatformWithdraw)
	admin.Get("/platform/withdrawals", h.ListPlatformWithdrawals)
	admin.Get("/reports", h.ListAuctionReports)
	admin.Post("/reports/:id/accept", h.AcceptAuctionReport)
	admin.Post("/reports/:id/reject", h.RejectAuctionReport)
	admin.Get("/appeals", h.ListRestrictionAppeals)
	admin.Post("/appeals/:id/accept", h.AcceptRestrictionAppeal)
	admin.Post("/appeals/:id/reject", h.RejectRestrictionAppeal)
	admin.Get("/moderation-actions", h.ListModerationActions)
	admin.Get("/moderation-actions/monthly-report", h.ModerationMonthlyReport)
	admin.Get("/moderation-actions/export.csv", h.ExportModerationCSV)
	admin.Get("/inbox", h.GetInbox)
	admin.Get("/search", h.GlobalSearch)
	admin.Get("/auctions/:id/detail", h.GetAuctionDetail)
	admin.Post("/auctions/:id/dispute/refund-buyer", h.AdminForceRefundBuyer)
	admin.Post("/auctions/:id/dispute/payout-seller", h.AdminForcePayoutSeller)
	admin.Post("/auctions/:id/dispute/extend-ship", h.AdminExtendShipDeadline)
	admin.Post("/auctions/:id/dispute/extend-confirm", h.AdminExtendConfirmDeadline)
	admin.Post("/users/:id/posting-ban", h.ApplyPostingBan)
	admin.Post("/users/:id/posting-unban", h.ClearPostingBan)
	admin.Post("/users/:id/adjust-reputation", h.AdjustUserReputation)
	admin.Get("/users/:id/moderation-history", h.ListUserModerationHistory)
	admin.Get("/user-withdrawals", h.ListUserWithdrawals)
	admin.Get("/dsar-requests", h.ListDSARRequests)
	admin.Patch("/dsar-requests/:id", h.UpdateDSARRequest)
	admin.Get("/privacy/breaches", h.ListPrivacyBreaches)
	admin.Post("/privacy/breaches", h.CreatePrivacyBreach)
	admin.Get("/privacy/dpia", h.ListDPIARecords)
	admin.Post("/privacy/dpia", h.CreateDPIARecord)
	admin.Get("/privacy/retention-jobs", h.ListRetentionJobsAdmin)
	admin.Get("/privacy/data-processors", h.ListDataProcessorsAdmin)
	admin.Post("/privacy/data-processors", h.CreateDataProcessorAdmin)
	admin.Patch("/privacy/data-processors/:id", h.UpdateDataProcessorAdmin)
	admin.Delete("/privacy/data-processors/:id", h.DeleteDataProcessorAdmin)
	admin.Post("/user-withdrawals/:id/refund", h.AdminRefundWithdrawal)
	admin.Get("/analytics/business", h.BusinessAnalytics)
	admin.Get("/analytics/categories", h.CategoryAnalytics)
	admin.Get("/analytics/suspicious-bids", h.ListSuspiciousBids)
	admin.Get("/settings/platform", h.GetPlatformSettings)
	admin.Patch("/settings/platform", h.UpdatePlatformSettings)
	admin.Post("/settings/test-notification", h.TestAdminNotification)
	admin.Get("/announcements", h.ListAnnouncements)
	admin.Post("/announcements", h.CreateAnnouncement)
	admin.Patch("/announcements/:id", h.UpdateAnnouncement)
	admin.Delete("/announcements/:id", h.DeleteAnnouncement)
	admin.Get("/money-flow/export.csv", h.ExportMoneyFlowCSV)

	addr := ":" + port
	go func() {
		fmt.Printf("pramool-backoffice-core listening on %s\n", addr)
		if err := app.Listen(addr); err != nil {
			fmt.Println("listen stopped:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = app.ShutdownWithContext(ctx)
}

func openDB() (*bun.DB, error) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_DSN"))
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	if dsn == "" {
		host := os.Getenv("DATABASE_HOST")
		p := os.Getenv("DATABASE_PORT")
		user := os.Getenv("DATABASE_USERNAME")
		pass := os.Getenv("DATABASE_PASSWORD")
		name := os.Getenv("DATABASE_NAME")
		if host == "" || user == "" || name == "" {
			return nil, fmt.Errorf("set DATABASE_URL or DATABASE_HOST, DATABASE_USERNAME, DATABASE_NAME")
		}
		if p == "" {
			p = "5432"
		}
		dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, p, name)
	}
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
	return bun.NewDB(sqldb, pgdialect.New()), nil
}
