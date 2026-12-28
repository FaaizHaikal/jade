package download

import (
	"context"
	"io"
	"sync"
	"time"

	"jade/internal/jade/service/setting"
)

type SpeedLimiter struct {
	settingReader  setting.Reader
	mu             sync.Mutex
	nextAllowedAt  time.Time
	activeLimitBit int64
}

func NewSpeedLimiter(settingReader setting.Reader) *SpeedLimiter {
	return &SpeedLimiter{settingReader: settingReader}
}

func (l *SpeedLimiter) Wait(ctx context.Context, bytes int64) error {
	limitBit := l.settingReader.GetSetting().Network.SpeedLimitBit
	if limitBit <= 0 || bytes <= 0 {
		return nil
	}
	if limitBit < 8 {
		return nil
	}
	limitBytes := float64(limitBit) / 8
	if limitBytes <= 0 {
		return nil
	}

	l.mu.Lock()
	now := time.Now()
	if l.activeLimitBit != int64(limitBit) {
		l.activeLimitBit = int64(limitBit)
		l.nextAllowedAt = now
	}

	if l.nextAllowedAt.Before(now) {
		l.nextAllowedAt = now
	}

	waitUntil := l.nextAllowedAt
	chunkDuration := time.Duration(float64(bytes) / limitBytes * float64(time.Second))
	l.nextAllowedAt = l.nextAllowedAt.Add(chunkDuration)
	l.mu.Unlock()

	wait := time.Until(waitUntil)
	if wait <= 0 {
		return nil
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}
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
	n, err := r.reader.Read(p)
	if n > 0 {
		if waitErr := r.limiter.Wait(r.ctx, int64(n)); waitErr != nil {
			return n, waitErr
		}
	}
	return n, err
}
