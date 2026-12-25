package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"jade/internal/constant"
	"jade/internal/jade/dao"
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
		return fmt.Errorf("failed to begin seed transaction: %w", err)
	}
	defer tx.Rollback()

	for key, value := range defaults {
		raw, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal default setting %q: %w", key, err)
		}

		_, err = tx.ExecContext(ctx, `
            INSERT OR IGNORE INTO settings (key, value, updated_at)
            VALUES (?, ?, ?)
        `, key, string(raw), time.Now().UnixMilli())

		if err != nil {
			return fmt.Errorf("failed to seed default setting %q: %w", key, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit default settings: %w", err)
	}

	return nil
}

func (r *settingRepository) GetSettings(ctx context.Context) (*dao.AppSetting, error) {
	var rows []dao.Setting
	if err := r.db.SelectContext(ctx, &rows, `SELECT key, value FROM settings`); err != nil {
		return nil, fmt.Errorf("failed to query settings: %w", err)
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
		return fmt.Errorf("failed to begin settings update: %w", err)
	}
	defer tx.Rollback()

	values := map[constant.AppSettingKey]any{
		constant.AppSettingKeyGeneral: settings.General,
		constant.AppSettingKeyNetwork: settings.Network,
	}

	for key, value := range values {
		raw, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal setting %q: %w", key, err)
		}

		result, err := tx.ExecContext(ctx, `
			UPDATE settings SET value = ?, updated_at = ?
			WHERE key = ?
		`, string(raw), time.Now().UnixMilli(), key)
		if err != nil {
			return fmt.Errorf("failed to update setting %q: %w", key, err)
		}

		rows, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to inspect setting update %q: %w", key, err)
		}
		if rows == 0 {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO settings (key, value, updated_at)
				VALUES (?, ?, ?)
			`, key, string(raw), time.Now().UnixMilli()); err != nil {
				return fmt.Errorf("failed to insert setting %q: %w", key, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit settings update: %w", err)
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
		return fmt.Errorf("failed to unmarshal setting %q: %w", key, err)
	}

	return nil
}
