# 實作單元：Magnet／torrent intake

**責任**：取得來源的不可變快照並抽取 infohash；M1 將擴充為 v1/v2 metainfo 驗證、檔名與大小限制。

**實作**：`internal/core/source.go` 的 `ParseMagnetInfoHash`。

**測試**：`internal/core/source_test.go` 先覆蓋正常 magnet、空 infohash 與非 magnet 輸入。

**完成條件**：解析失敗時不得建立下載；成功來源與其 metainfo 快照必須保存到雲端硬碟根目錄。
