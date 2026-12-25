package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mantrastra-567/hireflow-jobs/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func ptrTime(t time.Time) *time.Time { return &t }

func defaultVariants(basePrice float64, cap int) []models.Variant {
	second := basePrice + 15
	if basePrice == 0 {
		second = 0
	}
	return []models.Variant{
		{ID: "std", Label: "Standard", Price: basePrice, Stock: cap},
		{ID: "pro", Label: "Plus / Priority", Price: second, Stock: cap},
	}
}

func defaultLessons(title string) []models.Lesson {
	return []models.Lesson{
		{ID: "l1", Title: "1. Introduction to " + title, Duration: "12 min", Summary: "Core concepts, setup, and real-world walkthrough."},
		{ID: "l2", Title: "2. Applied Lab & Edge Cases", Duration: "18 min", Summary: "Hands-on debugging, state transitions, and verification."},
		{ID: "l3", Title: "3. Production Checklist", Duration: "15 min", Summary: "Validation, caching, and final review."},
	}
}

func defaultQuiz(title string) []models.QuizQuestion {
	return []models.QuizQuestion{
		{Prompt: "Which HTTP status code indicates a malformed resource ID in " + title + "?", Options: []string{"200 OK", "400 Bad Request", "404 Not Found", "500 Internal Server Error"}, CorrectOption: 1},
		{Prompt: "What should happen when Redis is temporarily unavailable?", Options: []string{"Panic immediately", "Degrade gracefully to MongoDB", "Return empty JSON forever", "Disable authentication"}, CorrectOption: 1},
		{Prompt: "Where should server-side pricing and ownership checks run?", Options: []string{"Browser localStorage", "CSS styles", "Backend API handlers", "Client query params"}, CorrectOption: 2},
	}
}

func EnsureSeeded(ctx context.Context, db *mongo.Database) error {
	count, err := db.Collection("items").CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("[Seed] Empty database detected — seeding competition fixtures...")
	return SeedAll(ctx, db, false)
}

func SeedAll(ctx context.Context, db *mongo.Database, reset bool) error {
	if reset {
		for _, col := range []string{"users", "items", "records", "audit_logs"} {
			_ = db.Collection(col).Drop(ctx)
		}
	}

	now := time.Now().UTC()
	userHash, _ := bcrypt.GenerateFromPassword([]byte("DemoUser@123"), 10)
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("DemoAdmin@123"), 10)
	superHash, _ := bcrypt.GenerateFromPassword([]byte("SuperAdmin@123"), 10)

	users := []models.User{
		{UserCode: "CND001", Name: "Demo Candidate", Email: "user@demo.local", Password: string(userHash), Role: "candidate", CreatedAt: now},
		{UserCode: "CND002", Name: "Alice Sharma", Email: "alice@demo.local", Password: string(userHash), Role: "candidate", CreatedAt: now},
		{UserCode: "ADM001", Name: "Operations Admin", Email: "admin@demo.local", Password: string(adminHash), Role: "admin", CreatedAt: now},
		{UserCode: "SUP001", Name: "Super Admin", Email: "superadmin@demo.local", Password: string(superHash), Role: "super_admin", CreatedAt: now},
	}
	for _, u := range users {
		_, _ = db.Collection("users").UpdateOne(
			ctx,
			bson.M{"email": u.Email},
			bson.M{"$setOnInsert": u},
			options.Update().SetUpsert(true),
		)
	}

	items := []models.PrimaryItem{
		{Slug: "job-01", Title: "Senior Go Backend Engineer", Subtitle: "Remote Series", Description: "Build distributed payment & event pipelines", Category: "Remote", Price: 145000.00, Capacity: 3, Rating: 4.9, RatingCount: 11, ImageURL: "/samples/item-01.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Junior", SalaryRange: "$95k - $165k", Location: "Remote - Global", Variants: defaultVariants(145000.00, 3), CreatedAt: now.Add(-time.Duration(1) * time.Hour), UpdatedAt: now},
		{Slug: "job-02", Title: "Staff Frontend Architect", Subtitle: "Remote Series", Description: "Lead Next.js & design system performance", Category: "Remote", Price: 160000.00, Capacity: 2, Rating: 4.8, RatingCount: 12, ImageURL: "/samples/item-02.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Mid", SalaryRange: "$95k - $165k", Location: "Bengaluru, IN", Variants: defaultVariants(160000.00, 2), CreatedAt: now.Add(-time.Duration(2) * time.Hour), UpdatedAt: now},
		{Slug: "job-03", Title: "Platform SRE Specialist", Subtitle: "Remote Series", Description: "Kubernetes, Terraform & observability stack", Category: "Remote", Price: 140000.00, Capacity: 2, Rating: 4.8, RatingCount: 13, ImageURL: "/samples/item-03.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Senior", SalaryRange: "$95k - $165k", Location: "San Francisco, US", Variants: defaultVariants(140000.00, 2), CreatedAt: now.Add(-time.Duration(3) * time.Hour), UpdatedAt: now},
		{Slug: "job-04", Title: "Full-Stack Product Engineer", Subtitle: "Remote Series", Description: "Ship end-to-end TypeScript & Go features", Category: "Remote", Price: 125000.00, Capacity: 4, Rating: 4.7, RatingCount: 14, ImageURL: "/samples/item-04.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Staff", SalaryRange: "$95k - $165k", Location: "London, UK", Variants: defaultVariants(125000.00, 4), CreatedAt: now.Add(-time.Duration(4) * time.Hour), UpdatedAt: now},
		{Slug: "job-05", Title: "Security Engineer — AppSec", Subtitle: "Remote Series", Description: "Threat modeling, JWT & API hardening", Category: "Remote", Price: 138000.00, Capacity: 1, Rating: 4.6, RatingCount: 15, ImageURL: "/samples/item-05.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Junior", SalaryRange: "$95k - $165k", Location: "Remote - Global", Variants: defaultVariants(138000.00, 1), CreatedAt: now.Add(-time.Duration(5) * time.Hour), UpdatedAt: now},
		{Slug: "job-06", Title: "Developer Advocate", Subtitle: "Remote Series", Description: "Write guides, sample repos & SDK tooling", Category: "Remote", Price: 115000.00, Capacity: 2, Rating: 4.5, RatingCount: 16, ImageURL: "/samples/item-06.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Mid", SalaryRange: "$95k - $165k", Location: "Bengaluru, IN", Variants: defaultVariants(115000.00, 2), CreatedAt: now.Add(-time.Duration(6) * time.Hour), UpdatedAt: now},
		{Slug: "job-07", Title: "Backend Systems Engineer", Subtitle: "Hybrid Series", Description: "High-throughput MongoDB & Redis services", Category: "Hybrid", Price: 132000.00, Capacity: 3, Rating: 4.8, RatingCount: 17, ImageURL: "/samples/item-07.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Senior", SalaryRange: "$95k - $165k", Location: "San Francisco, US", Variants: defaultVariants(132000.00, 3), CreatedAt: now.Add(-time.Duration(7) * time.Hour), UpdatedAt: now},
		{Slug: "job-08", Title: "React UI/UX Engineer", Subtitle: "Hybrid Series", Description: "Accessible component libraries & animations", Category: "Hybrid", Price: 118000.00, Capacity: 3, Rating: 4.7, RatingCount: 18, ImageURL: "/samples/item-08.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Staff", SalaryRange: "$95k - $165k", Location: "London, UK", Variants: defaultVariants(118000.00, 3), CreatedAt: now.Add(-time.Duration(8) * time.Hour), UpdatedAt: now},
		{Slug: "job-09", Title: "Data Pipeline Engineer", Subtitle: "Hybrid Series", Description: "ETL streaming with Go & Apache Arrow", Category: "Hybrid", Price: 128000.00, Capacity: 2, Rating: 4.6, RatingCount: 19, ImageURL: "/samples/item-09.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Junior", SalaryRange: "$95k - $165k", Location: "Remote - Global", Variants: defaultVariants(128000.00, 2), CreatedAt: now.Add(-time.Duration(9) * time.Hour), UpdatedAt: now},
		{Slug: "job-10", Title: "QA Automation Lead", Subtitle: "Hybrid Series", Description: "Playwright end-to-end & API contract suites", Category: "Hybrid", Price: 105000.00, Capacity: 2, Rating: 4.5, RatingCount: 20, ImageURL: "/samples/item-10.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Mid", SalaryRange: "$95k - $165k", Location: "Bengaluru, IN", Variants: defaultVariants(105000.00, 2), CreatedAt: now.Add(-time.Duration(10) * time.Hour), UpdatedAt: now},
		{Slug: "job-11", Title: "Cloud FinOps Analyst", Subtitle: "Hybrid Series", Description: "Optimize container workloads & telemetry", Category: "Hybrid", Price: 98000.00, Capacity: 2, Rating: 4.4, RatingCount: 21, ImageURL: "/samples/item-11.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Senior", SalaryRange: "$95k - $165k", Location: "San Francisco, US", Variants: defaultVariants(98000.00, 2), CreatedAt: now.Add(-time.Duration(11) * time.Hour), UpdatedAt: now},
		{Slug: "job-12", Title: "Mobile Engineer (React Native)", Subtitle: "Hybrid Series", Description: "Cross-platform offline-first checkout app", Category: "Hybrid", Price: 122000.00, Capacity: 2, Rating: 4.6, RatingCount: 22, ImageURL: "/samples/item-12.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Staff", SalaryRange: "$95k - $165k", Location: "London, UK", Variants: defaultVariants(122000.00, 2), Lessons: defaultLessons("Mobile Engineer (React Native)"), Quiz: defaultQuiz("Mobile Engineer (React Native)"), CreatedAt: now.Add(-time.Duration(12) * time.Hour), UpdatedAt: now},
		{Slug: "job-13", Title: "Core Infrastructure Engineer", Subtitle: "Onsite Series", Description: "Bare-metal networking & storage clusters", Category: "Onsite", Price: 150000.00, Capacity: 2, Rating: 4.9, RatingCount: 23, ImageURL: "/samples/item-13.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Junior", SalaryRange: "$95k - $165k", Location: "Remote - Global", Variants: defaultVariants(150000.00, 2), CreatedAt: now.Add(-time.Duration(13) * time.Hour), UpdatedAt: now},
		{Slug: "job-14", Title: "Applied ML Engineer", Subtitle: "Onsite Series", Description: "Inference optimization & retrieval ranking", Category: "Onsite", Price: 155000.00, Capacity: 2, Rating: 4.8, RatingCount: 24, ImageURL: "/samples/item-14.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Mid", SalaryRange: "$95k - $165k", Location: "Bengaluru, IN", Variants: defaultVariants(155000.00, 2), CreatedAt: now.Add(-time.Duration(14) * time.Hour), UpdatedAt: now},
		{Slug: "job-15", Title: "Database Reliability Engineer", Subtitle: "Onsite Series", Description: "MongoDB sharding, backups & query tuning", Category: "Onsite", Price: 136000.00, Capacity: 1, Rating: 4.7, RatingCount: 25, ImageURL: "/samples/item-15.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Senior", SalaryRange: "$95k - $165k", Location: "San Francisco, US", Variants: defaultVariants(136000.00, 1), CreatedAt: now.Add(-time.Duration(15) * time.Hour), UpdatedAt: now},
		{Slug: "job-16", Title: "Design Systems Lead", Subtitle: "Onsite Series", Description: "Tokens, typography & multi-brand themes", Category: "Onsite", Price: 130000.00, Capacity: 1, Rating: 4.6, RatingCount: 26, ImageURL: "/samples/item-16.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Staff", SalaryRange: "$95k - $165k", Location: "London, UK", Variants: defaultVariants(130000.00, 1), CreatedAt: now.Add(-time.Duration(16) * time.Hour), UpdatedAt: now},
		{Slug: "job-17", Title: "Engineering Manager", Subtitle: "Onsite Series", Description: "Lead 8-person core platform squad", Category: "Onsite", Price: 172000.00, Capacity: 1, Rating: 4.8, RatingCount: 27, ImageURL: "/samples/item-17.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Junior", SalaryRange: "$95k - $165k", Location: "Remote - Global", Variants: defaultVariants(172000.00, 1), CreatedAt: now.Add(-time.Duration(17) * time.Hour), UpdatedAt: now},
		{Slug: "job-18", Title: "Unpaid Open-Source Fellowship", Subtitle: "Remote Series", Description: "Zero-stipend community contribution cohort", Category: "Remote", Price: 0.00, Capacity: 10, Rating: 4.2, RatingCount: 28, ImageURL: "/samples/item-18.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Mid", SalaryRange: "$95k - $165k", Location: "Bengaluru, IN", Variants: defaultVariants(0.00, 10), CreatedAt: now.Add(-time.Duration(18) * time.Hour), UpdatedAt: now},
		{Slug: "job-19", Title: "Backend Engineering Intern", Subtitle: "Internship Series", Description: "12-week Go & MongoDB summer mentorship", Category: "Internship", Price: 32000.00, Capacity: 6, Rating: 4.7, RatingCount: 29, ImageURL: "/samples/item-19.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Senior", SalaryRange: "$95k - $165k", Location: "San Francisco, US", Variants: defaultVariants(32000.00, 6), CreatedAt: now.Add(-time.Duration(19) * time.Hour), UpdatedAt: now},
		{Slug: "job-20", Title: "Frontend Engineering Intern", Subtitle: "Internship Series", Description: "Build interactive React dashboards & tests", Category: "Internship", Price: 30000.00, Capacity: 5, Rating: 4.6, RatingCount: 30, ImageURL: "/samples/item-20.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Staff", SalaryRange: "$95k - $165k", Location: "London, UK", Variants: defaultVariants(30000.00, 5), CreatedAt: now.Add(-time.Duration(20) * time.Hour), UpdatedAt: now},
		{Slug: "job-21", Title: "DevOps Cloud Intern", Subtitle: "Internship Series", Description: "CI/CD pipelines, Docker & monitoring", Category: "Internship", Price: 31000.00, Capacity: 4, Rating: 4.5, RatingCount: 31, ImageURL: "/samples/item-21.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Junior", SalaryRange: "$95k - $165k", Location: "Remote - Global", Variants: defaultVariants(31000.00, 4), CreatedAt: now.Add(-time.Duration(21) * time.Hour), UpdatedAt: now},
		{Slug: "job-22", Title: "Product Design Intern", Subtitle: "Internship Series", Description: "Figma prototypes & accessibility audits", Category: "Internship", Price: 28000.00, Capacity: 3, Rating: 4.4, RatingCount: 32, ImageURL: "/samples/item-22.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Mid", SalaryRange: "$95k - $165k", Location: "Bengaluru, IN", Variants: defaultVariants(28000.00, 3), CreatedAt: now.Add(-time.Duration(22) * time.Hour), UpdatedAt: now},
		{Slug: "job-23", Title: "Data Science Intern", Subtitle: "Internship Series", Description: "Experimentation metrics & SQL notebooks", Category: "Internship", Price: 33000.00, Capacity: 4, Rating: 4.6, RatingCount: 33, ImageURL: "/samples/item-23.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Senior", SalaryRange: "$95k - $165k", Location: "San Francisco, US", Variants: defaultVariants(33000.00, 4), CreatedAt: now.Add(-time.Duration(23) * time.Hour), UpdatedAt: now},
		{Slug: "job-24", Title: "Filled 0-Openings Role", Subtitle: "Onsite Series", Description: "Zero remaining openings fixture role", Category: "Onsite", Price: 120000.00, Capacity: 0, Rating: 4.1, RatingCount: 34, ImageURL: "/samples/item-24.svg", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Staff", SalaryRange: "$95k - $165k", Location: "London, UK", Variants: defaultVariants(120000.00, 0), CreatedAt: now.Add(-time.Duration(24) * time.Hour), UpdatedAt: now},
		{Slug: "job-25", Title: "Expired Q1 Hiring Drive", Subtitle: "Remote Series", Description: "Closed application deadline fixture", Category: "Remote", Price: 110000.00, Capacity: 2, Rating: 4.0, RatingCount: 35, ImageURL: "/samples/item-25.svg", Status: "expired", ExpiresAt: ptrTime(now.AddDate(0, 0, -7)), ExperienceLevel: "Junior", SalaryRange: "$95k - $165k", Location: "Remote - Global", Variants: defaultVariants(110000.00, 2), CreatedAt: now.Add(-time.Duration(25) * time.Hour), UpdatedAt: now},
		{Slug: "job-26", Title: "Solutions Architect", Subtitle: "Hybrid Series", Description: "Enterprise onboarding & API integrations", Category: "Hybrid", Price: 135000.00, Capacity: 2, Rating: 4.5, RatingCount: 36, ImageURL: "", Status: "active", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), ExperienceLevel: "Mid", SalaryRange: "$95k - $165k", Location: "Bengaluru, IN", Variants: defaultVariants(135000.00, 2), CreatedAt: now.Add(-time.Duration(26) * time.Hour), UpdatedAt: now},
	}

	for _, item := range items {
		_, _ = db.Collection("items").UpdateOne(
			ctx,
			bson.M{"slug": item.Slug},
			bson.M{"$setOnInsert": item},
			options.Update().SetUpsert(true),
		)
	}

	var demoUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "user@demo.local"}).Decode(&demoUser)
	var aliceUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "alice@demo.local"}).Decode(&aliceUser)

	cur, _ := db.Collection("items").Find(ctx, bson.M{}, options.Find().SetLimit(8))
	var seededItems []models.PrimaryItem
	if cur != nil {
		_ = cur.All(ctx, &seededItems)
		cur.Close(ctx)
	}

	statuses := []string{"pending", "confirmed", "cancelled", "completed", "pending", "confirmed", "completed", "cancelled"}
	for i, it := range seededItems {
		ref := fmt.Sprintf("APP-%04d", 1001+i)
		u := demoUser
		if i%2 == 1 {
			u = aliceUser
		}
		ci := now.AddDate(0, 0, i+1)
		co := now.AddDate(0, 0, i+3)
		score := 2
		if i == 2 {
			score = 0
		} else if i%2 == 1 {
			score = 3
		}
		rec := models.SecondaryRecord{
			ReferenceCode: ref,
			UserID:        u.ID,
			UserEmail:     u.Email,
			UserName:      u.Name,
			TargetID:      it.ID,
			TargetTitle:   it.Title,
			VariantLabel:  "Standard",
			Quantity:      1,
			UnitPrice:     it.Price,
			TotalPrice:    it.Price,
			CheckIn:       &ci,
			CheckOut:      &co,
			Status:        statuses[i%len(statuses)],
			Progress:      (i % 3) * 33,
			QuizScore:     score,
			QuizSubmitted: i%2 == 0,
			CreatedAt:     now.Add(-time.Duration(i+1) * time.Hour),
			UpdatedAt:     now,
		}
		_, _ = db.Collection("records").UpdateOne(
			ctx,
			bson.M{"referenceCode": ref},
			bson.M{"$setOnInsert": rec},
			options.Update().SetUpsert(true),
		)
	}

	auditCount, _ := db.Collection("audit_logs").CountDocuments(ctx, bson.M{})
	if auditCount == 0 {
		var logs []interface{}
		for i := 1; i <= 26; i++ {
			logs = append(logs, models.AuditLog{
				ID:         primitive.NewObjectID(),
				ActorEmail: "admin@demo.local",
				ActorRole:  "admin",
				Action:     fmt.Sprintf("seed_event_%02d", i),
				Resource:   "job",
				Details:    fmt.Sprintf("Seeded audit fixture #%02d", i),
				CreatedAt:  now.Add(-time.Duration(i) * time.Minute),
			})
		}
		_, _ = db.Collection("audit_logs").InsertMany(ctx, logs)
	}

	log.Printf("[Seed] Ready: %d items, 4 accounts, %d audit logs", len(items), 26)
	return nil
}