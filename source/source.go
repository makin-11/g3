package source

import (
	"fmt"
	"io"
	"os"
)

// FileSource はファイルからIQをチャンク単位で読み込む
type FileSource struct {
	filename  string
	file      *os.File
	chunkSize int // サンプル数
}

// NewFileSource ファイルソース作成
func NewFileSource(fname string, chunkSize int) (*FileSource, error) {
	f, err := os.Open(fname)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	return &FileSource{
		filename:  fname,
		file:      f,
		chunkSize: chunkSize,
	}, nil
}

// Close ファイルクローズ
func (f *FileSource) Close() error {
	if f.file != nil {
		return f.file.Close()
	}
	return nil
}

// 事前に計算されたDCオフセットの固定値
const (
	dcOffsetI = -3.94 //4.1398
	dcOffsetQ = 3.24  //-3.2422
)

// ReadIQ チャンク単位でIQを返し、固定のDCオフセットを除去する
func (f *FileSource) ReadIQ() ([]complex128, error) {
	if f.file == nil {
		return nil, fmt.Errorf("file not opened")
	}

	buf := make([]byte, 2*f.chunkSize) // I/Qは交互にint8として格納されていると仮定
	n, err := f.file.Read(buf)
	if n == 0 {
		if err == io.EOF {
			return nil, io.EOF
		}
		return nil, fmt.Errorf("read error: %w", err)
	}

	samples := n / 2
	chunk := make([]complex128, samples)

	// 生の int8 値から固定のDCオフセットを差し引きながら、complex128 に変換
	for i := 0; i < samples; i++ {
		correctedI := (float64(int8(buf[2*i])) - dcOffsetI) / 128
		correctedQ := (float64(int8(buf[2*i+1])) - dcOffsetQ) / 128

		chunk[i] = complex(correctedI, correctedQ)
	}

	return chunk, nil
}
