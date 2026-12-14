package db

import "context"

// Attachment is one user-supplied file tied to a task. Images carry bytes on
// disk and are sent to the model as image blocks; pdf/text kinds carry
// extracted text for prompt injection.
type Attachment struct {
	ID        int64  `json:"id"`
	TaskID    int64  `json:"task_id"`
	Name      string `json:"name"`
	MIME      string `json:"mime"`
	Kind      string `json:"kind"` // image|pdf|text|other
	Path      string `json:"-"`    // relative to the store dir's attachments/
	Extracted string `json:"-"`
	Size      int64  `json:"size"`
	CreatedAt int64  `json:"created_at"`
}

// AddAttachment inserts an attachment row and returns its id.
func (d *DB) AddAttachment(ctx context.Context, a Attachment) (int64, error) {
	res, err := d.db.ExecContext(ctx,
		`INSERT INTO attachments(task_id, name, mime, kind, path, extracted, size)
		 VALUES(?,?,?,?,?,?,?)`,
		a.TaskID, a.Name, a.MIME, a.Kind, a.Path, a.Extracted, a.Size)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListAttachments returns a task's attachments in upload order.
func (d *DB) ListAttachments(ctx context.Context, taskID int64) ([]Attachment, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, task_id, name, mime, kind, path, extracted, size, created_at
		 FROM attachments WHERE task_id=? ORDER BY id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Attachment
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.TaskID, &a.Name, &a.MIME, &a.Kind, &a.Path, &a.Extracted, &a.Size, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetAttachment loads one attachment by id.
func (d *DB) GetAttachment(ctx context.Context, id int64) (*Attachment, error) {
	row := d.db.QueryRowContext(ctx,
		`SELECT id, task_id, name, mime, kind, path, extracted, size, created_at
		 FROM attachments WHERE id=?`, id)
	var a Attachment
	if err := row.Scan(&a.ID, &a.TaskID, &a.Name, &a.MIME, &a.Kind, &a.Path, &a.Extracted, &a.Size, &a.CreatedAt); err != nil {
		return nil, err
	}
	return &a, nil
}
