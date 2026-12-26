// Author: Lutong.li
package tapm_redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	redisTracerName = "github.com/TAPM/tapm/tapm_redis"
)

type RedisHook struct {
}

func (r *RedisHook) DialHook(next redis.DialHook) redis.DialHook {
	return next
}

func (r *RedisHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	Tracer := otel.Tracer(redisTracerName)
	return func(ctx context.Context, cmd redis.Cmder) error {
		ctx, span := Tracer.Start(ctx, "redisProcessCmd")
		span.SetAttributes(attribute.String("cmd", truncate(cmd.String())),
			attribute.Bool("tapm_redis", true))
		defer span.End()
		err := next(ctx, cmd)
		//if err != nil && err != redis.Nil {
		if err != nil {
			span.SetAttributes((attribute.Bool("error", true)))
			span.RecordError(err, trace.WithStackTrace(true))
		}
		return err
	}
}

func (r *RedisHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	Tracer := otel.Tracer(redisTracerName)
	return func(ctx context.Context, cmds []redis.Cmder) error {
		ctx, span := Tracer.Start(ctx, "redisPipeline")

		span.SetAttributes(attribute.Int("cmd.count", len(cmds)),
			attribute.String("cmd", truncate(fmt.Sprintf("%v", cmds))),
			attribute.Bool("tapm_redis", true),
		)
		defer span.End()
		err := next(ctx, cmds)
		if err != nil && err != redis.Nil {
			span.SetAttributes((attribute.Bool("error", true)))
			span.RecordError(err, trace.WithStackTrace(true))
		}
		return err
	}
}
