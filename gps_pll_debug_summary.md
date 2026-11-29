# GPS L1 C/A SDR — PLL ロック不具合 デバッグまとめ

> Go言語実装 / HackRF / 4.92 Msps / オフライン処理  
> 3社（G・C・M）のレビューを統合したまとめ

---

## 前提・状況

- Acquisition は成功（PRN 2 / 9 検出済み、FFTベース、10ms coherent integration）
- FLL は比較的安定（1秒観測、frequency error 平均・分散 1Hz以下、2秒継続でPLLへ移行）
- PLL 開始時点で carrier NCO は真値から ±1.5〜2 Hz 以内
- **問題：PLL がロックしない**

### 観測症状
- 1ms integration：振幅小、IQ平面で中心付近を回る
- 10ms integration：振幅増、IQ平面でドーナツ状
- 真値近傍で ±0.5 Hz 程度振動、lock しかけて弾かれる感じ

---

## 診断：3社共通の結論

**「PLL理論の問題ではなく、実装の更新順序・符号・離散化のどれか1〜2箇所のバグ」**

- HackRF の位相雑音は原因ではない（世界中でHackRF + GNSS-SDR が動いている）
- 2nd order PLL で十分（静止・オフライン処理なら3rd orderは不要）
- 残留ドップラー ±1〜2 Hz は問題ない（10ms積分での位相回転 ≈ 7.2度）

---

## バグ優先度マップ（コードレビュー後）

### 🔴 致命的（3社一致）

#### ① `updateFreq(+=)` — 周波数の二重蓄積

```go
// バグ実装
p.integrator += p.ki * rawErr        // integratorが「推定ドップラー周波数」を保持
correction := (prop + p.integrator) / (2 * math.Pi)
n.freqHz += correction               // さらに += で積み上げ → 二重積分
```

**何が起きているか：**  
`integrator` がすでに「必要なドップラー周波数の推定値（絶対値）」を持っているのに、
`freqHz` に毎回 `+=` で加算し続けるため、周波数が爆走する。

| 変数 | 意味 | 正しい更新 |
|---|---|---|
| `integrator` | 誤差の累積＝「必要な周波数の推定値」 | `+=`（累積する） |
| `freqHz` | NCOが実際に出す周波数（物理値） | `=`（上書きする） |

**修正方法：**

```go
// After
n.freqHz = baseDoppler + correction
// baseDoppler = Acquisition で得たドップラー推定値
```

**車のハンドルのたとえ（G社）：**
- 正しい：「右3度にして」→ 3度にする（上書き）
- バグ：「右3度必要」→ 前回にさらに3度追加→ どんどん回り続ける

---

#### ② ループ係数 kp/ki の更新周期 T ミスマッチ

```go
if l.acc.PLLcnt < 5 {
    return false  // → PLL更新周期は実質 5ms（または10ms）
}
```

- `kp/ki` を `T=1ms` で設計していると、実際のループゲインが **5〜10倍** になる
- 「真値近傍で振動・押し返される」はゲイン過大の典型症状

**修正方法：** 実際の更新周期（5msなら `T=0.005`）で kp/ki を再設計

---

#### ③ integrator の Ts 未包含

```go
p.integrator += p.ki * rawErr  // Ts が未包含
// 本来は: p.integrator += p.ki * T * rawErr
```

`ki` に `T` を含めておかないと、更新周期が変わったときに積分速度がズレる。  
T=1ms 前提の ki を 5ms 更新で使うと積分器が過大蓄積。

---

#### ④ discriminate() の極性 — atan2(Q,I) vs atan2(Q,abs(I))

nav bit 反転で `I < 0` になると `atan2(Q,I)` は π ジャンプする。  
Costas BPSK では `atan2(Q, abs(I))` が定石。

```go
// 推奨
return math.Atan2(q, math.Abs(i))
```

---

### 🟡 要確認（2社以上）

| # | 内容 |
|---|---|
| ⑤ | carrierNCO の初期周波数：Acquisition 結果を setFreq() で正しく引き継いでいるか |
| ⑥ | 位相誤差の直接補正：10ms積分では `updatePhase(-rawErr)` を併用すると位相段差を防げる |
| ⑦ | codeNCO の負方向 wrap 欠落：`phase < 0` の wrap がない |
| ⑧ | PLL update 内の `time.Sleep()` を削除推奨 |

---

### 🟢 問題なし（3社確認済み）

- carrier NCO の位相生成順序（`lo = exp(j·phase)` → `phase += 2π·f/fs`）
- 単位系（freqHz を Hz で持ち 2π·fs で割る）
- ミキシングの符号（cos(φ)−j·sin(φ) で正の周波数を下げる向き）

---

## 推奨アクション（今すぐやる順）

```
1. DLL を停止（固定 code phase）→ PLL 単独動作で切り分け
2. 1ms 積分に戻す → nav bit 境界問題を排除
3. P-only ループ（ki=0）で符号確認
   → 発散するなら符号反転を試す
4. freqHz = baseDoppler + correction に変更（+=→= ）
5. T = 実際の更新周期で kp/ki を再設計
6. discriminator を atan2(Q, abs(I)) に固定
```

---

## 2種類のPLL設計（混在がバグの本質）

| 型 | loop filterの出力 | NCO更新 |
|---|---|---|
| **絶対値型** | 「必要な周波数そのもの」 | `=` で上書き |
| **増分型（incremental）** | 「前回からの差分」 | `+=` で加算 |

今の実装は「integrator が絶対値型の累積をしているのに、NCO は増分型の `+=` で受け取っている」という不一致。

増分型に統一する場合：
```go
delta := kp*(e[n]-e[n-1]) + ki*e[n]
freqHz += delta  // delta は「今回ちょっとだけ増減」という差分
```

---

## 各社の特徴的な視点

| | G社 | C社 | M社 |
|---|---|---|---|
| 最重要視 | NCO更新タイミング・T不一致 | 「+=か=か」の設計不整合 | 符号・スケーリング・離散化 |
| 独自提案 | Open loop IQ観測を推奨 | incremental form への書き換えルート | PI形式への簡略化で切り分け |
| 比喩 | 蛇口・車の運転 | 車のハンドル（段階的） | ラジオのつまみ |




## memo
'''go
switch l.state {

case FLLmode:

    if l.fllAcc.Ready() {
        fllCorr := l.fll.Update(...)
        l.carrNCO.addFreq(fllCorr)
        l.fllAcc.Reset()
    }

    if l.dllAcc.Ready() {
        dllCorr := l.dll.Update(...)
        l.codeNCO.addFreq(dllCorr)
        l.dllAcc.Reset()
    }

case widePLL:

    if l.pllAcc.Ready() {
        pllCorr := l.pll.Update(...)
        l.carrNCO.setFreq(pllCorr)
        l.pllAcc.Reset()
    }

    if l.dllAcc.Ready() {
        dllCorr := l.dll.Update(...)
        l.codeNCO.addFreq(dllCorr)
        l.dllAcc.Reset()
    }
}
'''