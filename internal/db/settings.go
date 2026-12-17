package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Setting keys stored in the settings table (server-wide, set from the UI).
const (
	SettingPlaybook   = "playbook" // "on" = agents may consult the engineering playbook
	SettingLLMFormat  = "llm.format"
	SettingLLMModel   = "llm.model"
	SettingLLMBaseURL = "llm.base_url"
	SettingLLMAPIKey  = "llm.api_key"
)

// GetSetting returns the stored value for key; "" when never set.
func (d *DB) GetSetting(ctx context.Context, key string) (string, error) {
	var v string
	err := d.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return v, nil
}

// SetSetting upserts one setting value.
func (d *DB) SetSetting(ctx context.Context, key, value string) error {
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO settings(key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value)
	if err != nil {
		return fmt.Errorf("set setting %q: %w", key, err)
	}
	return nil
}

// PlaybookEnabled reports whether agents may use the engineering playbook:
// opt-in through settings, default off.
func (d *DB) PlaybookEnabled(ctx context.Context) (bool, error) {
	v, err := d.GetSetting(ctx, SettingPlaybook)
	return v == "on", err
}
