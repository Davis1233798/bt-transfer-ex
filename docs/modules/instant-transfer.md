# 實作單元：內容目錄秒傳決策

**責任**：只在完整、可讀、manifest 一致且請求者已授權時決定 `InstantReuse`；其他情況一律 `DownloadNeeded`。

**實作**：`internal/core/instant.go` 的 `DecideTransfer`。

**測試**：`internal/core/instant_test.go` 覆蓋命中、不完整、manifest 不一致與未授權內容。

**完成條件**：決策與證據（infohash、manifest 版本、授權結果）寫入審計事件；秒傳不得啟動新的 BT download。
