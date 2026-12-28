package dao

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"time"
)

// UnixMilliTime is a time.Time that reads/writes Unix milliseconds in SQLite.
type UnixMilliTime struct {
	time.Time
}

func NewUnixMilliTime(t time.Time) UnixMilliTime {
	return UnixMilliTime{Time: t}
}

func NewUnixMilliTimeNow() UnixMilliTime {
	return UnixMilliTime{Time: time.Now()}
}

func (t *UnixMilliTime) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		t.Time = time.Time{}
		return nil
	case int64:
		t.Time = time.UnixMilli(v)
		return nil
	case int32:
		t.Time = time.UnixMilli(int64(v))
		return nil
	case []byte:
		ms, err := strconv.ParseInt(string(v), 10, 64)
		if err != nil {
			return fmt.Errorf("parse unix milli %q: %w", string(v), err)
		}
		t.Time = time.UnixMilli(ms)
		return nil
	case string:
		ms, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("parse unix milli %q: %w", v, err)
		}
		t.Time = time.UnixMilli(ms)
		return nil
	case time.Time:
		t.Time = v
		return nil
	default:
		return fmt.Errorf("cannot scan %T into UnixMilliTime", src)
	}
}

func (t UnixMilliTime) Value() (driver.Value, error) {
	return t.Time.UnixMilli(), nil
}

// NullUnixMilliTime handles nullable Unix-milli columns.
type NullUnixMilliTime struct {
	Time  time.Time
	Valid bool
}

func NewNullUnixMilliTime(t *time.Time) NullUnixMilliTime {
	if t == nil {
		return NullUnixMilliTime{}
	}
	return NullUnixMilliTime{Time: *t, Valid: true}
}

func NewNullUnixMilliTimeNow() NullUnixMilliTime {
	return NullUnixMilliTime{Time: time.Now(), Valid: true}
}

func (t *NullUnixMilliTime) Scan(src any) error {
	if src == nil {
		t.Time = time.Time{}
		t.Valid = false
		return nil
	}
	var um UnixMilliTime
	if err := um.Scan(src); err != nil {
		return err
	}
	t.Time = um.Time
	t.Valid = true
	return nil
}

func (t NullUnixMilliTime) Value() (driver.Value, error) {
	if !t.Valid {
		return nil, nil
	}
	return t.Time.UnixMilli(), nil
}

func (t NullUnixMilliTime) Ptr() *time.Time {
	if !t.Valid {
		return nil
	}
	tt := t.Time
	return &tt
}
