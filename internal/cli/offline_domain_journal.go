package cli

import (
	"bufio"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type journalWatermark struct {
	ID     int64
	Digest string
}

func initialJournalWatermark() journalWatermark {
	h := sha256.Sum256(nil)
	return journalWatermark{Digest: hex.EncodeToString(h[:])}
}

func readJournalWatermark(root string) (journalWatermark, error) {
	path := filepath.Join(root, "journal.watermark")
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 {
		return journalWatermark{}, errors.New("offline: missing or unsafe journal watermark")
	}
	f, err := os.Open(path)
	if err != nil {
		return journalWatermark{}, err
	}
	defer func() { _ = f.Close() }()
	scanner := bufio.NewScanner(f)
	var last journalWatermark
	first := true
	for scanner.Scan() {
		var next journalWatermark
		if err := json.Unmarshal(scanner.Bytes(), &next); err != nil || next.ID < 0 || len(next.Digest) != 64 {
			return journalWatermark{}, errors.New("offline: damaged journal watermark")
		}
		if first {
			if next != initialJournalWatermark() {
				return journalWatermark{}, errors.New("offline: invalid initial journal watermark")
			}
			first = false
		} else if next.ID <= last.ID {
			return journalWatermark{}, errors.New("offline: nonmonotone journal watermark")
		}
		last = next
	}
	if err := scanner.Err(); err != nil {
		return journalWatermark{}, err
	}
	if first {
		return journalWatermark{}, errors.New("offline: empty journal watermark")
	}
	return last, nil
}

func eventDigest(ctx context.Context, db *storage.DB, limit int64) (string, error) {
	rows, err := db.QueryContext(ctx, `SELECT id,run_id,task_id,type,actor,payload_json,correlation_id,created_at FROM events WHERE id<=? ORDER BY id`, limit)
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()
	h := sha256.New()
	for rows.Next() {
		var id int64
		var run, typ, actor, payload, corr, created string
		var task sql.NullString
		if err := rows.Scan(&id, &run, &task, &typ, &actor, &payload, &corr, &created); err != nil {
			return "", err
		}
		raw, err := json.Marshal([]any{id, run, task, typ, actor, payload, corr, created})
		if err != nil {
			return "", err
		}
		if _, err := h.Write(append(raw, '\n')); err != nil {
			return "", err
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func verifyJournalWatermark(ctx context.Context, db *storage.DB, root string) error {
	marker, err := readJournalWatermark(root)
	if err != nil {
		return err
	}
	digest, err := eventDigest(ctx, db, marker.ID)
	if err != nil {
		return err
	}
	if digest != marker.Digest {
		return errors.New("offline: journal rollback or audit mismatch")
	}
	return nil
}

func sealJournalWatermark(ctx context.Context, db *storage.DB, root string) error {
	if err := verifyJournalWatermark(ctx, db, root); err != nil {
		return err
	}
	old, err := readJournalWatermark(root)
	if err != nil {
		return err
	}
	var id int64
	if err := db.QueryRowContext(ctx, `SELECT coalesce(max(id),0) FROM events`).Scan(&id); err != nil {
		return err
	}
	if id == old.ID {
		return nil
	}
	if id < old.ID {
		return errors.New("offline: journal event sequence rolled back")
	}
	digest, err := eventDigest(ctx, db, id)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(journalWatermark{ID: id, Digest: digest})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(root, "journal.watermark"), os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	_, writeErr := fmt.Fprintln(f, string(raw))
	return errors.Join(writeErr, f.Sync(), f.Close())
}
