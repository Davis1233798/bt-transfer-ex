# 實作單元：存取規則

**責任**：僅允許資源擁有者讀取其工作和目的地設定。

**實作**：`internal/core/access.go` 的 `CanAccess`。

**測試**：`internal/core/access_test.go` 覆蓋同一使用者、不同使用者與空擁有者。

**完成條件**：M1 API 對越權資源回傳 404 或 403；OAuth token 只存在加密秘密儲存與 server memory，從不回傳瀏覽器。
