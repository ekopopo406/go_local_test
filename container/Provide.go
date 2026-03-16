package container

import (
	"context"
	apptypes "go_web_test/appTypes"
	initconfig "go_web_test/initConfig"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/twmb/franz-go/pkg/kgo"
	"gorm.io/gorm/logger"
)

func ProvideLog(cfgLog *initconfig.LogConfig, cfgApp *initconfig.AppConfig) logger.Interface {
	logger := initconfig.InitGormLogger(cfgLog, cfgApp.Mode)
	return logger
}

// provideDB 需要 Config 和 Logger
func ProvideDB(cfgDB *initconfig.DatabaseConfig, logger logger.Interface) apptypes.MainDB {
	db := initconfig.GetDBConnectWithLogger(cfgDB.DSN(), logger)
	return apptypes.MainDB{DB: db}
}

// provideRedisService 需要 Config
func ProvideRedisService(cfg *initconfig.RedisConfig) apptypes.MainRedis {

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Host + ":" + strconv.Itoa(cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 可选：在这里做连接测试
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		// 根据项目需要：panic、返回 error、log.Fatal 等
		panic("failed to connect to redis: " + err.Error())
	}
	return apptypes.MainRedis{Client: rdb}
}

// provideKafka 需要 Config
func ProvideKafka(cfg *initconfig.KafkaConfig) apptypes.MainKafka {
	kafkaOpts := []kgo.Opt{
		kgo.SeedBrokers(cfg.KafkaBrokers), // []string 从配置读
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
	return apptypes.MainKafka{Client: client}
}
