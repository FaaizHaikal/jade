package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"jade/internal/constant"
	"jade/internal/jade/dao"
	"jade/internal/logging"
	"time"

	"github.com/jmoiron/sqlx"
)

type SettingRepository interface {
	SeedDefault(ctx context.Context) error
	GetSettings(ctx context.Context) (*dao.AppSetting, error)
	UpdateSettings(ctx context.Context, settings *dao.AppSetting) error
}

var _ SettingRepository = (*settingRepository)(nil)

type settingRepository struct {
	db *sqlx.DB
}

func NewSettingRepository(db *sqlx.DB) SettingRepository {
	return &settingRepository{
		db: db,
	}
}

func (r *settingRepository) SeedDefault(ctx context.Context) error {
	defaults := map[constant.AppSettingKey]any{
		constant.AppSettingKeyGeneral: dao.NewDefaultGeneralSetting(),
		constant.AppSettingKeyNetwork: dao.NewDefaultNetworkSetting(),
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return logging.Wrap("begin settings seed transaction", err)
	}
	defer tx.Rollback()

	for key, value := range defaults {
		raw, err := json.Marshal(value)
		if err != nil {
			return logging.Wrap(fmt.Sprintf("marshal default setting %q", key), err)
		}

		_, err = tx.ExecContext(ctx, `
            INSERT OR IGNORE INTO settings (key, value, updated_at)
            VALUES (?, ?, ?)
        `, key, string(raw), time.Now().UnixMilli())

		if err != nil {
			return logging.Wrap(fmt.Sprintf("seed default setting %q", key), err)
		}
	}

	if err := tx.Commit(); err != nil {
		return logging.Wrap("commit default settings", err)
	}

	return nil
}

func (r *settingRepository) GetSettings(ctx context.Context) (*dao.AppSetting, error) {
	var rows []dao.Setting
	if err := r.db.SelectContext(ctx, &rows, `SELECT key, value FROM settings`); err != nil {
		return nil, logging.Wrap("query settings", err)
	}

	var settings dao.AppSetting
	for _, row := range rows {
		if err := unmarshalSetting(constant.AppSettingKey(row.Key), row.Value, &settings); err != nil {
			return nil, err
		}
	}

	return &settings, nil
}

func (r *settingRepository) UpdateSettings(ctx context.Context, settings *dao.AppSetting) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return logging.Wrap("begin settings update transaction", err)
	}
	defer tx.Rollback()

	values := map[constant.AppSettingKey]any{
		constant.AppSettingKeyGeneral: settings.General,
		constant.AppSettingKeyNetwork: settings.Network,
	}

	for key, value := range values {
		raw, err := json.Marshal(value)
		if err != nil {
			return logging.Wrap(fmt.Sprintf("marshal setting %q", key), err)
		}

		result, err := tx.ExecContext(ctx, `
			UPDATE settings SET value = ?, updated_at = ?
			WHERE key = ?
		`, string(raw), time.Now().UnixMilli(), key)
		if err != nil {
			return logging.Wrap(fmt.Sprintf("update setting %q", key), err)
		}

		rows, err := result.RowsAffected()
		if err != nil {
			return logging.Wrap(fmt.Sprintf("inspect setting update %q", key), err)
		}
		if rows == 0 {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO settings (key, value, updated_at)
				VALUES (?, ?, ?)
			`, key, string(raw), time.Now().UnixMilli()); err != nil {
				return logging.Wrap(fmt.Sprintf("insert setting %q", key), err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return logging.Wrap("commit settings update", err)
	}
	return nil
}

func unmarshalSetting(key constant.AppSettingKey, raw json.RawMessage, settings *dao.AppSetting) error {
	var target any

	switch key {
	case constant.AppSettingKeyGeneral:
		target = &settings.General

	case constant.AppSettingKeyNetwork:
		target = &settings.Network

	default:
		return nil // ignore unknown settings
	}

	if err := json.Unmarshal(raw, target); err != nil {
		return logging.Wrap(fmt.Sprintf("unmarshal setting %q", key), err)
	}

	return nil
}
