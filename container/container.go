package container

import (
	"go_web_test/auth"
	"go_web_test/controllers"
	initconfig "go_web_test/initConfig"
	"go_web_test/kafkawares"
	"go_web_test/repositories"
	"go_web_test/services"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"gorm.io/gorm"
)

type Container struct {
	DB             *gorm.DB
	UserRepo       *repositories.UserRepository
	UserService    *services.UserService
	UserController *controllers.UserController
	AuthController *controllers.AuthController
	RedisStore     *auth.RedisStore
	AuthService    *services.AuthService
	Producer       *kafkawares.Producer
	Kafka          *kgo.Client
}

func NewContainer(cfg *initconfig.Config) *Container {
	gormLogger := initconfig.InitGormLogger(&cfg.Log, cfg.GetMode())

	db := initconfig.GetDBConnectWithLogger(cfg.Database.DSN(), gormLogger)

	kafkaOpts := []kgo.Opt{
		kgo.SeedBrokers(cfg.KafkaInfo.KafkaBrokers), // []string 从配置读
		kgo.WithLogger(kgo.BasicLogger(os.Stdout, kgo.LogLevelInfo, nil)),
		kgo.AllowAutoTopicCreation(), // 开发方便，生产慎用
		kgo.ProducerBatchCompression(kgo.SnappyCompression()),
		kgo.RequiredAcks(kgo.AllISRAcks()),       // 安全
		kgo.ProducerBatchMaxBytes(1_000_000),     // 1MB
		kgo.ProducerLinger(5 * time.Millisecond), // 小延迟高吞吐
	}

	client, err := kgo.NewClient(kafkaOpts...)
	if err != nil {
		log.Fatalf("kafka client init fail: %v", err)
	}

	producer := kafkawares.NewProducer(client)

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo, producer)
	userController := controllers.NewUserController(userService)

	redisStore := auth.NewRedisStore(cfg.Redis.Host+":"+strconv.Itoa(cfg.Redis.Port), cfg.Redis.Password, cfg.Redis.DB)

	authService := services.NewAuthService(userRepo, redisStore,
		cfg.JwtInfo.AccessSecret,
		cfg.JwtInfo.RefreshSecret,
		cfg.JwtInfo.AccessTTL*time.Minute,
		cfg.JwtInfo.RefreshTTL*time.Hour)
	authController := controllers.NewAuthController(authService)

	return &Container{
		DB:             db,
		UserRepo:       userRepo,
		UserService:    userService,
		UserController: userController,
		AuthService:    authService,
		AuthController: authController,
		Kafka:          client,
	}
}
