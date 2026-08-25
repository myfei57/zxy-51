package audit

import (
	"time"

	"github.com/google/uuid"

	"pvstation/internal/store"
)

type Entry struct {
	ID      string
	Kind    string
	Subject string
	Detail  string
	At      time.Time
}

type Recorder struct {
	fs *store.FileStore
}

func NewRecorder(fs *store.FileStore) *Recorder {
	return &Recorder{fs: fs}
}

func (r *Recorder) Record(kind, subject, detail string) (Entry, error) {
	entry := Entry{
		ID:      uuid.NewString(),
		Kind:    kind,
		Subject: subject,
		Detail:  detail,
		At:      time.Now().UTC(),
	}
	if err := r.fs.AppendJSONL("audit/audit.jsonl", entry); err != nil {
		return Entry{}, err
	}
	return entry, nil
}

func (r *Recorder) List(limit int) ([]Entry, error) {
	rows, err := r.fs.ReadJSONL("audit/audit.jsonl")
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(rows))
	for _, row := range rows {
		at, _ := row["At"].(string)
		parsed, _ := time.Parse(time.RFC3339, at)
		entries = append(entries, Entry{
			ID:      toString(row["ID"]),
			Kind:    toString(row["Kind"]),
			Subject: toString(row["Subject"]),
			Detail:  toString(row["Detail"]),
			At:      parsed,
		})
	}
	if limit > 0 && len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}
	return entries, nil
}

func toString(v any) string {
	text, _ := v.(string)
	return text
}
