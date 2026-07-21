# 實作單元：雲端目的地選擇

**責任**：限制持久化目的地為第一期支援的 OneDrive 或 Google Drive。

**實作**：`internal/core/destination.go` 的 `Provider.Valid`。

**測試**：`internal/core/destination_test.go` 接受兩個支援供應商並拒絕未知值。

**完成條件**：M2 adapter 以 Graph 或 Google Drive API 驗證資料夾權限、支援 resumable upload，並回報遠端 object ID。
