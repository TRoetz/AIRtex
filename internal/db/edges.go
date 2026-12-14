package db

import "context"

// Edge is one lineage relation between nodes.
type Edge struct {
	ID     int64
	TaskID int64
	Src    int64
	Dst    int64
	Rel    string
}

// ListEdges returns edges leaving (dir="out") or entering (dir="in") a node.
func (d *DB) ListEdges(ctx context.Context, taskID, nodeID int64, dir string, limit int) ([]*Edge, error) {
	col := "src"
	if dir == "in" {
		col = "dst"
	}
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, task_id, src, dst, rel FROM edges WHERE task_id=? AND `+col+`=? ORDER BY id LIMIT ?`,
		taskID, nodeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Edge
	for rows.Next() {
		e := &Edge{}
		if err := rows.Scan(&e.ID, &e.TaskID, &e.Src, &e.Dst, &e.Rel); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
