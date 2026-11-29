package source

// SignalSource は IQサンプルを読み込むためのインターフェース
type SignalSource interface {
	ReadIQ() ([]complex128, error)
}

// ----------------------------
// Dummy 実装
// ----------------------------
type DummySource struct{}

// NewDummy は DummySource を作成
func NewDummy() *DummySource {
	return &DummySource{}
}

// ReadIQ は何も返さないダミー実装
func (d *DummySource) ReadIQ() ([]complex128, error) {
	// TODO: ここにファイル読み込みや HackRF からの実データ取得処理を実装
	return nil, nil
}

// ----------------------------
// 例: HackRF 用の枠組み（未実装）
// ----------------------------
type HackRFSource struct {
	// デバイスハンドルや設定をここに保持
}

// NewHackRF は HackRFSource を作成
func NewHackRF() *HackRFSource {
	return &HackRFSource{}
}

// ReadIQ は HackRF からのIQ読み込み（まだダミー）
func (h *HackRFSource) ReadIQ() ([]complex128, error) {
	// TODO: 実際の HackRF 読み込み処理
	return nil, nil
}
