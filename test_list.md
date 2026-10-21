# 測試清單與通過標準

本清單供下一位執行者新增、執行與判斷測試。所有測試資料必須是合法自有內容；不得讓測試將持久檔案寫入 OCI 本機磁碟。

## 已存在的單元測試

| 測試檔 | 主要測試項目 | 通過標準 |
| --- | --- | --- |
| `internal/core/access_test.go` | 資源擁有者存取、跨使用者拒絕、空擁有者拒絕。 | 只有非空且相同的 owner/requester 可存取。 |
| `internal/core/destination_test.go` | 支援的持久雲端供應商。 | 只接受 `onedrive` 與 `google_drive`。 |
| `internal/core/instant_test.go` | 完整、可讀、manifest 一致且已授權的內容是否秒傳。 | 僅所有條件皆成立時得到 `instant_reuse`；其餘均為 `download_needed`。 |
| `internal/core/job_test.go` | 工作狀態機。 | 只允許 queued→running/cancelled、running→completed/cancelled；完成工作不可重跑。 |
| `internal/core/source_test.go` | magnet BTIH 解析。 | 有效 magnet 回傳正規化 hash；空 hash 和非 magnet 必須失敗。 |
| `internal/core/storage_policy_test.go` | 雲端硬碟為必須條件與 OCI scratch 邊界。 | 僅有效 OneDrive/Google Drive 根目錄、非持久 local 設定與可解析且非負 TTL 可通過。 |

執行目前全部單元測試：

```bash
go test ./...
go test -race ./...
go test -cover ./...
go vet ./...
```

目前通過標準：四個命令 exit code 為 0，且 `internal/core` statement coverage 至少 85%。

## 必須先新增的測試（依建構順序）

| 階段 | 測試類型與主要項目 | 通過標準 |
| --- | --- | --- |
| 雲端設定 | config unit tests：缺少 provider/root/OAuth 設定、負 TTL、local persistent path。 | 無效設定使 application readiness 失敗，不會開始 intake。 |
| OneDrive adapter | `httptest` contract：root probe、folder permission、resumable upload、download、checksum、429/5xx retry。 | 物件寫入指定根目錄，回傳 remote ID；重試不重複建立檔案；token 不出現在 response/log。 |
| Google Drive adapter | 同 OneDrive contract，另測 upload session 恢復。 | 行為符合共用 `Drive` interface，失敗可安全續傳。 |
| Scratch manager | 加密、TTL cleanup、cancel cleanup、worker crash cleanup、磁碟配額。 | 沒有完成內容留在 OCI；過期／取消 scratch 被清除。 |
| PostgreSQL | migrations、repository、tenant isolation、idempotency、restart recovery。 | 只保存 metadata 和 remote object reference；同一 idempotency key 不產生兩個工作。 |
| Intake | v1/v2 magnet、`.torrent` metainfo、檔名／大小限制、惡意或不合法輸入。 | 成功來源快照寫雲端；失敗輸入零下載、零工作。 |
| BT worker | piece hash、peer policy、pause/resume/cancel、配額、retry。 | 僅驗證 piece 能進雲端；重啟後正確恢復或取消。 |
| 秒傳整合 | catalog 命中／未命中／不完整／manifest 不符／未授權／競態。 | 僅有效命中跳過 BT；其他情況安全回落下載且留下審計事件。 |
| API/SSE | authentication、RBAC、idempotency、取消、SSE 順序與 reconnect。 | 使用者只見自己的資料；不重複副作用；進度不倒退。 |
| Web E2E | Windows Chrome、macOS Safari、鍵盤操作、目的地選擇、工作進度與錯誤。 | 指定瀏覽器均可完成合法測試傳輸且 WCAG 基本鍵盤流程可用。 |
| CI/CD | workflow lint、PR validation、main SSH deploy、systemd active、readiness smoke。 | PR 不部署；main 成功部署且 `.env` 權限為 0600，服務 active/ready。 |

## 驗收測試與證據

依 `docs/acceptance-plan.md` 執行 AC-00 至 AC-09。每項必須保存測試日期、commit SHA、測試帳戶、工作 ID、infohash／manifest checksum、雲端 remote object ID 與自動化報告或截圖。以下任一情況視為不通過：持久檔案出現在 OCI、本應回落的來源被標記秒傳、跨帳戶讀取成功、OAuth token 進入 log/API、重試造成重複檔案、或 PR workflow 觸發部署。
