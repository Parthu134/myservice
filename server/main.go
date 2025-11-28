package server

import (
	"context"
	"log"
	"myservice/api/rest"
	"myservice/api/rpc"
	"myservice/internal/cache"
	"myservice/internal/models"
	"myservice/internal/repo"
	"myservice/internal/service"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "myservice/pb"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	DNS := getenv("DATABASE_DNS", "host=postgres user=postgres password=postgres dbname=myapp port=5432 sslmode=disable")
	redisAddr := getenv("REDIS_ADDR", "localhost:6379")
	grpcAddr := getenv("GRPC_ADDR", ":50051")
	httpAddr := getenv("HTTP_ADDR", ":8080")

	db, err := gorm.Open(postgres.Open(DNS), &gorm.Config{})
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		log.Printf("redis ping failed: %v (continuing without error)", err)
	}

	userRepo := repo.NewUserRepo(db)
	redisCache := cache.NewRedisCache(rdb)
	userSvc := service.NewUserService(userRepo, redisCache)

	app := fiber.New()
	restHandler := rest.NewHandler(userSvc)
	restHandler.RegisterRoutes(app)

	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("listen grpc: %v", err)
	}
	grpcSrv := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcSrv, rpc.NewGRPCServer(userSvc))

	go func() {
		log.Printf("HTTP listening %s", httpAddr)
		if err := app.Listen(httpAddr); err != nil {
			log.Printf("fiber stop: %v", err)
		}
	}()

	go func() {
		log.Printf("grpc listening: %s", grpcAddr)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Printf("grpc serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Printf("shutting down...")

	_, channel := context.WithTimeout(context.Background(), 10*time.Second)
	defer channel()
	_ = app.Shutdown()
	grpcSrv.GracefulStop()
	_ = rdb.Close()
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
