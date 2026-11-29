# 2026/09/7
## Claudeにやってもらった。
- チラチラ見ながらも、自分で実装をする。
- まずは、devdocのpdfを消化しよう。コードを書くのはじわじわにして、疑問点を解消すること！
# 2026/07/26
## 再開　違和感を言語化
- dll/pll/fllについて、責務の分離がいまいち。configとstateの２個の構造体でまとめる。
- 構造体のネストが深くなるのは、内部的には仕方ない。でも外にむき出しにしないで、メソッドなどでカプセルして隠蔽。
- Accumという構造体がドメインぽくないので、命名をかえる。coherentSumなど。構造体ふえるけど、どうせカプセルするのでドメイン用語にしておく。
- またはStateにsumIPとsumQPのフィールドを持たせるのでもよい。
- Trackのメソッドをもっと配線だけに徹する。case fll > fll.updateくらいで終わりにして、内部でctnを積算したり、ctnが目的の回数に達したら、discriminateしたり、フラグ更新したり。ncoの更新をしたり。まい1ms渡されるけど、素通りしてncoの更新がおきない or 10msにたっしたからnco更新　のような流れも fll.update/pll.update/dll.updateの中でやる。
- updateていう語感がいまいちかも。updateしないときがメインだし。
‐ またはncoの更新までをtrackにいれる。場所的に最後。でもくどいかも。毎１msで周波数の更新値を書き出すかたちにならないか？実際は未更新のときが９回ある。？ncoの更新はtrackの責務か各pll.fll.dllの責務か、または別の責務か。３番目もありかも。
- 各pll,dll.fllでncoの更新をおこなうと、carrer aided dll updateはやりにくい。trackでやるばあいすっきりかける

# 2026/05/21
## 実験中
- 無理やり係数をいじくりまわせば、2値にはなるので、いったんコミット。
- disc: I*Q型、bn:20Hz > 5Hz、係数計算: kd=1.0, 
- nallow以降後に、kp += 270を足して比例分を補強すると、2値にわかれるが、たんなるノイズをロックの可能性もある。この時ＣＮ０が低い。
‐　ノイズにロックしているだけの可能性もあるので、Cn0をみながら調整。調整後、なんでこんな係数運用なのか検討。

# 2026/5/10
## todo
* config.yamlとconfig.goの変数名がキャメルとかスネークとか混ざっている点を修正。

# 2026/5/4
## 修正点
* バンド幅と自然周波数の関係式の中で、自然周波数をHz単位にしている可能性があるが、そのあとに弁別器出力の単位(ラジアン)と合ってない。さらに。その後補正値としてまとめる段階でHzに変換してるから、二重にHzにしていると思う。
----
# 2026/5/3
## 試すこと
* 段階的にpllのバンド幅を下げる、pllはfllより繊細なため、pllになったらばらつきも周波数増えることは普通。
* しきい値は周波数誤差ほ移動平均とか？i/qの比率とか？今の段階で一応Ｉ軸には乗ってるので、i/qの比率は使えるかもしれない。
* csvのプロッターは時系列データすべて平面に載せると濃淡がないから分からない。バンド幅下げたあとのプロットをみたら2値買ってるかもしれない。
* dllの実装。これの実装してノイズを減らすといえ発想してなかったので試す。

# 2026/04/27/AM
## 状況（GNSS L1 C/A トラッキング実装）

### 現在の状態

* アクイジションは成功している
* コード同期は取れている（Prompt相関で十分な振幅あり）
* I/Qはドーナツ状に分布（位相が連続的に回転）
* 推定ドップラー：-90〜-100 Hz をNCOに設定済み

### 観測された挙動

* 位相 `atan2(Q, I)` が時間とともに連続的に増加
* 毎msで約0.3〜0.6 rad回転
* → 残留周波数誤差 約50〜100 Hz
* 相関振幅は安定（SNR良好）
* ※以前の±πクラスタは「毎回初期位相をリセットしていたことによる人工的な挙動」であり、現在は解消済み

---

### 現在の実装

* NCOでキャリア生成：

  ```go
  phase += step
  ```

* baseband化：

  ```go
  baseband = IQ * conj(LO)
  ```

* Promptコードで1msコヒーレント積分

* 位相誤差推定：

  ```go
  phaseErr := math.Atan2(QP, IP)
  ```

* 初期位相補正（1回のみ）：

  ```go
  if !initialized {
      phase -= phaseErr
  }
  ```

* 1次PLL（位相のみ補正）：

  ```go
  phase -= phaseErr * Kp
  ```

* 周波数は固定（acqDopplerのみ）

---

## 問題の本質

* acquisitionのドップラー推定は粗い（±100Hz程度の誤差）
* 現在は周波数補正ループが無い
* そのため残留周波数誤差により位相が回転し続ける
* PLL（位相補正）のみでは回転は止まらない

---

## 次にやるべきこと（最重要）

### FLL（Frequency Lock Loop）を追加

```go
dphi := phaseErr - prevPhaseErr
l.carr.AddFreq(-dphi * Kf)
prevPhaseErr = phaseErr
```

＋既存PLL：

```go
l.carr.phase -= phaseErr * Kp
```

---

## パラメータ初期値

```go
Kp := 0.1
Kf := 200.0
```

---

## 期待される結果

* 数msで位相回転が停止
* ドーナツ → 収束（I軸付近）
* Q → 0に収束
* I → 安定（ビット検出可能）
* NCO周波数が真のドップラーへ収束

---

## 補足

* 現在のドーナツ状IQは「正常な未ロック状態」
* 捕捉は完全に成功している
* 問題は設計上の未実装（FLL欠如）

---

## ゴール

* FLLで周波数収束
* PLLで位相ロック
* ナビビット復調へ


# 2026/4/22  構造体の設計、識別子の設計

## Todo
* code/prntable.goにあるprntableのinitはスライスのインデックスを手掛かりにコードテーブルのLUTをセットしているが、これはQZSで破綻する。飛び飛びprnだから。
* 上を回避するには、Mapでセットするように変更。
* codeパッケージにCodeという構造体を定義したので、これをつかってprncode周辺の古いコードを変更していく。
* signal/replicaも同様。現在はacqパッケージにreplicaを詰め込んでるから切り出していくこと。
* code/のCode構造体のprnもSignalKeyに置き換えでいいかも。
* acqとか中身があっているか疑おう。ベランダの3衛星しかみえてないIQデータだからそのうち、レファレンスと生IQを再取得
* acq/trackなど単体でテストできるcobraとかいいな。
* **足場を固める！**　　
* **所感：** SignalKeyで識別しを縦串できるようになったので、すっきり。。　

```
C:.
├─cmd
│  └─logs
├─internal
│  ├─acq  //まだ荒れ地
│  ├─code　// もうすこし改善
│  ├─config
│  ├─export
│  │  └─csv
│  ├─gnss // よくなってきた。
│  ├─receiver
│  ├─signal　//まだreplicaだけ。将来つかうかも？
│  ├─source
│  └─trk
└─logs
```

---





---

## まとめ

- Signalkeyは「最初に生成して最後まで持ち回す」
- Acquireの引数にも戻り値にもSignalを含める
- 各レイヤーはSignalKeyを読むだけ（変更しない）

👉 SignalKey = 主語  
👉 Result/Track = 状態・結果


----
----



# 2026/04/21　ディレクトリ構成を刷新
---
* しばらく下記に固定。変更はそれほど困難ではない。internalにするほどのものでなくても、めんどくさがらずgoの流儀に乗っかる。
```
C:.
├─cmd
│  └─logs
└─internal
    ├─acq
    ├─config
    ├─dsp      # prntable,prncode,replica,
    ├─export
    │  └─csv   # log for single channel
    ├─gnss     # signalID,spec,iota,types.
    ├─receiver # receiver handler
    ├─source   # select file source
    └─trk 
```

* ディレクトリ構成はしばらく固定。
* 構造体の名称をすこし変えたい。gnss.Targetとか
* dspパッケージのreplica.goの呼び出し方を把握すれば、tracking loopにはいれるはず。
* prntable.prncodeもやや微妙化もinitという手法は再検討。愚直に関数を都度読んで、スライスにセットするべきか？
* いま、頭に叩き込むべきは、gnss/dspパッケージ。他は読めばすぐわかる。


**所感:** goの流儀に乗っかってやる方が、面倒なことが起きない。依存関係なんちゃらとか。



# 追記　夜


## GNSS SDR Goパッケージ構成（決定版：internal重視）

「定義」と「計算」を分離し、プロジェクトの柔軟性と保守性を最大化する構成です。

---

### 1. ディレクトリ構成
外部への公開を前提としない `internal` パッケージを活用し、プロジェクト内での名前の衝突を回避します。

```text
.
├── cmd/
│   └── sdr-receiver/     // mainパッケージ
├── internal/
│   ├── gnss/             // 【心臓部】信号の設計図
│   │   ├── l1ca.go       // PRNチップ生成（論理）
│   │   ├── replica.go    // 物理信号生成ロジック
│   │   └── constants.go  // GNSS共通定数
│   ├── acquisition/      // 【FFTバッファ等を持ち、gnssを利用
│   │   └── search.go     
│   └── tracking/         // 【追尾】ループフィルタ等を持ち、gnssを利用
│       └── loop.go       
```

---

### 2. 核心となるデータ構造 (`internal/gnss`)

「何であるか」を定義し、計算用のワークエリア（FFTバッファ等）を一切排除したクリーンな構造です。

#### **l1ca.go (論理定義)**
```go
package gnss

// Code は PRN チップ列そのものを表す（論理的な1023チップ）
type Code struct {
    PRN   int
    Chips []int8 // 1023 chips (+1 or -1)
}

// NewL1CA は指定されたPRN番号のチップ列を生成して返す
func NewL1CA(prn int) *Code {
    // PRN生成ロジックをここに実装
    return &Code{PRN: prn, Chips: make([]int8, 1023)}
}
```

#### **replica.go (物理定義)**
```go
package gnss

// Replica は、あるサンプリングレートにおける信号の状態を持つ
type Replica struct {
    Target     *Code
    SampleRate float64
    // ここには FFT バッファなどは持たせない！
}

// GetSample は指定されたフェーズ（チップ位置）におけるチップ値を返す
// トラッキング（DLL）などで軽量に呼び出せる
func (r *Replica) GetSample(phase float64) int8 {
    // phase(0.0-1023.0)に基づいたサンプリングロジック
    return r.Target.Chips[int(phase)%1023]
}
```

---

### 3. 各パッケージの役割

* **internal/gnss:**
    信号の「真実」を定義。他の自作パッケージに依存せず、標準ライブラリのみで構成。将来のコピペ流用も容易。
* **internal/acquisition:**
    `gnss.Code` を受け取り、**自分自身が管理するFFTバッファ**で計算して「検索用の複素レプリカ」を生成・保持する。
* **internal/tracking:**
    `gnss.Replica` を参照。ループフィルタの状態を持ち、`GetSample` を使って相関器を回す。

---

### 4. この設計のメリット
* **名前空間の整理:** `gnss.Code` や `gnss.Replica` と呼ぶことで、コードの意味が明確になり、変数名の衝突がなくなります。
* **メモリ効率:** トラッキング時に、アクイジション用の巨大なバッファを引きずり回す必要がありません。
* **保守性:** 信号の仕様変更（L5対応など）は `gnss` パッケージ、アルゴリズムの改善は `acquisition/tracking` パッケージと、作業範囲を明確に分離できます。






----



# 0421 無駄を削除。認知負荷を減らす。
---
* fileSource.goとsdr.goは同じレイヤーの関数なので、共通ファイルにしてよいかもしれないので検討
* replica> replica.goとprncode.goはかなり性質がちがう。replica.goはfftreplicaとして、fftパッケージでもいいかも。prncode.goは定数ポイ性質があるので、置き場所があるかも。
* consttantsフォルダはconst.goしかない。configフォルダはconfign.goとvalidate.goがある。性質はちがうけれど、サイズが小さいので大きいくくりで一つのフォルダにしてもいいか？しかしながら、やはりconfigは独立がいいかも。
* signal>signal.goとtarget.go、constants>const.goは完全に重複している。よく検討。ここはmainから順に読んでいって、納得のいく形にする。constをどこに置くか定まらないまま走ったため今の状態。
* 今後はtreeコマンドでフォルダが少なくなる、ファイルが少なくなることを確認しながら進める。

```
C:.
├─app
│  ├─acq
│  ├─calculation
│  ├─config
│  ├─constants
│  ├─decoding
│  ├─navigation
│  ├─replica
│  ├─rx
│  ├─signal
│  └─trk
├─cmd
│  └─logs
└─debug
```

* **所感:** 頭の中で半数するのではなく、しっかりと言語化、文章化を行わなければ整理されない。定着しない。
