# 實作單元：雲端硬碟政策

**責任**：在接受 BT 來源前，驗證指定的雲端硬碟設定；明確禁止將使用者檔案或持久工作資料存於 OCI 本機磁碟。OCI 本機只允許 worker 加密 scratch，且必須有可解析且非負的 TTL。

**實作**：`internal/core/storage_policy.go` 的 `ValidateCloudDrive`。目前僅驗證啟動設定；M2 的 OneDrive／Google Drive adapters 必須以此設定建立根目錄並將所有 content、metainfo、job output 寫入該根目錄。

**測試**：`internal/core/storage_policy_test.go` 測試已接受的 OneDrive／Google Drive 設定，並拒絕未知供應商、空根目錄、把持久資料設為 local 或沒有、無法解析、為負值的 scratch TTL 的設定。

**完成條件**：API 在設定無效時不可 ready；每項持久檔案都有遠端 object ID 和 provider，且 restart 後可從雲端重新讀取。
