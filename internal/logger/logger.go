package logger

import (
	"context"

	"go.uber.org/zap"
)

var L *zap.Logger

func Init(dev bool) {
	var err error
	if dev {
		L, err = zap.NewDevelopment()
	} else {
		L, err = zap.NewProduction()
	}
	if err != nil {
		panic(err)
	}
}

func GetLoggerFromContext(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return L
	}
	if rid, ok := ctx.Value(requestIDKey).(string); ok {
		return L.With(zap.String("request_id", rid))
	}
	return L
}
