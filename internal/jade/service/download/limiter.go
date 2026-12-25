package download

import (
	"context"
	"io"
	"sync"
	"time"

	"jade/internal/jade/service/setting"
)

type SpeedLimiter struct {
	settingReader setting.Reader
	mu            sync.Mutex
	windowStart   time.Time
	windowBytes   int64
}

func NewSpeedLimiter(settingReader setting.Reader) *SpeedLimiter {
	return &SpeedLimiter{settingReader: settingReader}
}

func (l *SpeedLimiter) Wait(ctx context.Context, bytes int64) error {
	limitBit := l.settingReader.GetSetting().Network.SpeedLimitBit
	if limitBit <= 0 || bytes <= 0 {
		return nil
	}
	limitBytes := int64(limitBit) / 8
	if limitBytes <= 0 {
		limitBytes = 1
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if l.windowStart.IsZero() || now.Sub(l.windowStart) >= time.Second {
		l.windowStart = now
		l.windowBytes = 0
	}
	if l.windowBytes+bytes > limitBytes {
		wait := time.Second - time.Since(l.windowStart)
		if wait > 0 {
			timer := time.NewTimer(wait)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}
		l.windowStart = time.Now()
		l.windowBytes = 0
	}
	l.windowBytes += bytes
	return nil
}

type LimitedReader struct {
	ctx     context.Context
	reader  io.Reader
	limiter *SpeedLimiter
}

func NewLimitedReader(ctx context.Context, reader io.Reader, limiter *SpeedLimiter) io.Reader {
	return &LimitedReader{ctx: ctx, reader: reader, limiter: limiter}
}

func (r *LimitedReader) Read(p []byte) (int, error) {
	if err := r.limiter.Wait(r.ctx, int64(len(p))); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}
