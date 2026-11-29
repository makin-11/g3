# Goで使うシンプルな CSVログ出力パッケージ（GNSSログ向け・改良版）

この例は、Goプロジェクトで **どのパッケージからでも安全にCSVログを出力するためのパッケージ**です。  
GNSSトラッキングなど **1msループのログ出力**を想定しつつ、並列処理（goroutine）でも壊れないようにしています。

※ 元の「debugパッケージ」から設計を整理し、**安全性と拡張性を強化**しています。

---

# 特徴

- CSVファイル自動生成
- 出力ディレクトリ自動作成
- ファイルごとに自動管理
- goroutine安全（mutex）
- エラー処理あり
- 即時Flush（デバッグ用途）
- ON/OFF切り替え可能
- どのパッケージからでも利用可能

---

# ディレクトリ構成（推奨）

```
project/
 ├ cmd/
 │   └ app/
 │       └ main.go
 │
 └ internal/
     └ export/
         └ csv/
             └ writer.go
```

---

# internal/export/csv/writer.go

```go
package exportcsv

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

// float書き込み
func (w *Writer) WriteFloat(name string, v ...float64) error {
	if !w.Enable {
		return nil
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	cw, err := w.getWriter(name)
	if err != nil {
		return err
	}

	rec := make([]string, len(v))
	for i := range v {
		rec[i] = strconv.FormatFloat(v[i], 'f', 6, 64)
	}

	if err := cw.Write(rec); err != nil {
		return err
	}

	// デバッグ用途なので即Flush
	cw.Flush()
	return cw.Error()
}

// 内部：writer取得 or 作成
func (w *Writer) getWriter(name string) (*csv.Writer, error) {
	if cw, ok := w.writers[name]; ok {
		return cw, nil
	}

	path := filepath.Join(w.dir, name+".csv")

	f, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("create file failed: %w", err)
	}

	cw := csv.NewWriter(f)

	w.writers[name] = cw
	w.files[name] = f

	return cw, nil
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
```

---

# main.go

```go
package main

import (
	"log"

	"project/internal/export/csv"
)

func main() {

	w, err := exportcsv.New("logs")
	if err != nil {
		log.Fatal(err)
	}
	defer w.Close()

	// 例: receiver起動など
	run(w)
}
```

---

# tracking/tracking.go

```go
package tracking

import "project/internal/export/csv"

type Tracker struct {
	writer *exportcsv.Writer
}

func New(w *exportcsv.Writer) *Tracker {
	return &Tracker{writer: w}
}

func (t *Tracker) Update(ti float64, freqErr float64, phaseErr float64) {

	_ = t.writer.WriteFloat(
		"tracking",
		ti,
		freqErr,
		phaseErr,
	)
}
```

---

# 実行すると

自動で作られる

```
logs/
   tracking.csv
```

---

# GNSS用途（PRNごとログ）

衛星ごとにログを分けたい場合

```go
t.writer.WriteFloat(
    fmt.Sprintf("track_prn%02d", prn),
    t,
    freqErr,
    phaseErr,
)
```

生成される

```
logs/
   track_prn01.csv
   track_prn02.csv
   track_prn03.csv
```

---

# ログ停止

```go
w.Enable = false
```

これだけで **ログ完全停止**。

---

# この設計のポイント

## ① グローバルを使わない
```go
writer *exportcsv.Writer
```
→ テストしやすい・安全

---

## ② goroutineでも壊れない
```go
mu sync.Mutex
```
→ 同時書き込みでもCSVが壊れない

---

## ③ 「debug」ではなく「export」
CSV出力は

- デバッグ
- 可視化
- 検証

に使われるため、**機能として扱う方が自然**

---

## ④ 依存関係がシンプル

```
tracking → export/csv
```

余計な責務を持たない

---

# まとめ

- 「どこからでも呼べる」は維持
- でもグローバルは排除
- 並列でも安全
- 構造もGoらしく整理

👉 小さい変更で、長く使えるコードになる