package apptypes

import (
	"github.com/redis/go-redis/v9"
	"github.com/twmb/franz-go/pkg/kgo"
	"gorm.io/gorm"
)

type MainDB struct{ *gorm.DB }
type MainRedis struct{ *redis.Client }
type MainKafka struct{ *kgo.Client }
