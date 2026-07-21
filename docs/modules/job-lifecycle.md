# 實作單元：工作狀態機

**責任**：限制工作可從排隊到執行／取消，以及執行到完成／取消，避免 worker 重啟或競態造成非法狀態。

**實作**：`internal/core/job.go` 的 `CanTransition`。

**測試**：`internal/core/job_test.go` 覆蓋兩個合法轉換與完成工作不可重跑。

**完成條件**：M2 將狀態和 idempotency key 存入 PostgreSQL，取消後必須刪除雲端暫存或排入清理工作。
