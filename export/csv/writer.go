package csv

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

type Writer struct {
	mu      sync.Mutex
	writers map[string]*csv.Writer
	files   map[string]*os.File
	dir     string
	Enable  bool
}

// コンストラクタ
func New(dir string) (*Writer, error) {
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return nil, err
	}

	return &Writer{
		writers: make(map[string]*csv.Writer),
		files:   make(map[string]*os.File),
		dir:     dir,
		Enable:  true,
	}, nil
}

func (w *Writer) getWriter(name string) (*csv.Writer, bool, error) {
	if cw, ok := w.writers[name]; ok {
		return cw, false, nil
	}

	path := filepath.Join(w.dir, name+".csv")

	f, err := os.Create(path)
	if err != nil {
		return nil, false, fmt.Errorf("create file failed: %w", err)
	}

	cw := csv.NewWriter(f)

	w.writers[name] = cw
	w.files[name] = f

	return cw, true, nil
}
func (w *Writer) WriteFloat(name string, header []string, v ...float64) error {
	if !w.Enable {
		return nil
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	cw, isNew, err := w.getWriter(name)
	if err != nil {
		return err
	}

	// ★ 新規ファイルならヘッダ書く
	if isNew && header != nil {
		if err := cw.Write(header); err != nil {
			return err
		}
	}

	rec := make([]string, len(v))
	for i := range v {
		rec[i] = strconv.FormatFloat(v[i], 'f', 6, 64)
	}

	if err := cw.Write(rec); err != nil {
		return err
	}

	cw.Flush()
	return cw.Error()
}

// 全クローズ
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	var firstErr error

	for name, cw := range w.writers {
		cw.Flush()
		if err := cw.Error(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("flush error (%s): %w", name, err)
		}
	}

	for name, f := range w.files {
		if err := f.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close error (%s): %w", name, err)
		}
	}

	return firstErr
}
