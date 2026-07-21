# Cloud Transfer 開發計畫（Go）

## 1. 目標與邊界

建立一個瀏覽器 Web App，供 Windows 與 macOS 使用者使用；後端由 Go 執行。第一版支援磁力連結與 `.torrent`，可將使用者有權處理的內容傳送至使用者授權的 Microsoft 365 OneDrive 或 Google Drive。此服務不內建公開侵權內容搜尋、推薦或索引；使用者需確認擁有下載、保存及轉存內容的權利。

雲端硬碟是啟用來源匯入的前置條件，不是後續可選功能：OCI 的小型本機磁碟只存加密且具 TTL 的 scratch；所有使用者檔案、metainfo、完成內容、工作產物與審計匯出都要寫進專用 OneDrive／Google Drive 根資料夾。設定格式見 `config/cloud-drive.env.example`，每個實作單元與測試入口見 [模組索引](modules/README.md)。

「BT 秒傳」不可只依名稱判斷：系統必須解析並驗證 infohash、確認內容索引有完整檔案清單與可讀的已完成物件，才建立使用者的邏輯參照；接著仍依目的地雲端的 API 做 server-side copy 或串流上傳。索引未命中、內容不完整、檔案清單不一致或權限不符時，排入正常 BT 下載。

## 2. 建議架構

```text
Web browser (Windows/macOS)
  └─ HTTPS API (Go: chi/net/http) ── PostgreSQL
       ├─ Auth & encrypted OAuth token store
       ├─ Source intake (magnet/torrent parser)
       ├─ Transfer orchestrator / durable job queue
       ├─ Content catalogue + cloud-drive object references
       ├─ BT worker (isolated process/network policy)
       └─ Storage adapters: OneDrive (Microsoft Graph), Google Drive
```

* 前端：React/TypeScript SPA；只透過 HTTPS API，不在桌面安裝原生程式，因此 Win/macOS 通用。
* API：Go 1.24、REST + SSE（工作進度）；所有非同步命令具 idempotency key。
* 資料：PostgreSQL 僅記錄使用者、連線、工作、審計與雲端物件參照；使用者檔案、metainfo、完成內容和輸出存於 OneDrive 或 Google Drive。OAuth refresh token 以 KMS/主金鑰 envelope encryption 加密。
* 執行：API、排程器和 BT worker 分開部署；worker 以 resource limits、允許清單網路政策、反惡意檔案掃描和配額隔離。

## 3. 節點、先寫的 Go 測試與實作順序

每個節點必須先新增單元測試，再寫最小實作使測試變綠；跨節點以整合／端對端測試鎖定契約。初始可執行的契約位於 `internal/core/*_test.go`。

| 順序 | 節點 | 先寫測試 | 完成定義 |
| --- | --- | --- | --- |
| 0 | 雲端硬碟基礎 | `storage_policy_test`、OneDrive/Google Drive root probe contract tests | 未配置雲端根目錄即拒絕 ready；持久檔案不會寫 OCI 本機。 |
| 1 | 領域核心 | `source_test`、`instant_test`、`destination_test`、`job_test`、`access_test` | 不依賴 HTTP/DB 的規則全部通過。 |
| 2 | 專案骨架與設定 | config 缺值、密鑰不外洩、health/readiness tests | `cmd/api`、migration、Docker Compose 及 CI 可重現。 |
| 3 | 帳戶與安全 | signup/login、session rotation、CSRF、token encryption、tenant isolation tests | OAuth token 永不回傳給前端或日誌。 |
| 4 | 來源匯入 | magnet v1/v2、torrent metainfo、大小/檔名限制、拒絕非法輸入 tests | 建立不可變的來源快照與 infohash。 |
| 5 | BT worker | peer policy、piece hash、pause/resume/cancel、磁碟配額、重試 tests | 僅接受驗證後 piece；可恢復工作。 |
| 6 | 內容目錄與秒傳 | 命中、未命中、不完整、權限拒絕、檔案清單不符、競態去重 tests | 僅完整且授權內容會 `InstantReuse`，其餘下載。 |
| 7 | 雲端接收器 | Graph/Google OAuth callback、folder validation、multipart/resumable upload、429/5xx retry、checksum tests | OneDrive 與 Google Drive 均可選資料夾並恢復上傳。 |
| 8 | 工作編排與 API | create/list/get/cancel、idempotency、SSE ordering、RBAC tests | API 在重送與 worker 重啟下不會重複寫入。 |
| 9 | Web App、維運與發布 | browser component、accessibility、migration rollback、backup restore、security tests | Win/macOS E2E 與 staging 演練通過，才可 production canary。 |

## 4. Go 開發工作流

1. 為一個可觀察行為先寫 table-driven test，命名 `Test<Aggregate>_<Behavior>`；測試不得依實際雲端帳戶或公開 swarm。
2. 執行 `go test ./...`，確認測試因尚未實作而失敗，再以最小領域程式使其通過。
3. 對邊界加 contract test：以 `httptest.Server` 模擬 Microsoft Graph / Google Drive，驗證 OAuth、重試、分段上傳和錯誤映射。
4. 在 PostgreSQL Testcontainers（CI）跑 migration/repository integration tests；用 fake clock 與 deterministic queue 測試重試。
5. 使用 `go vet ./...`、`staticcheck ./...`、`go test -race ./...` 和 `go test -cover ./...`；新核心套件覆蓋率門檻 85%。
6. 合併前執行 Playwright E2E、OWASP dependency scan、容器掃描與 staging smoke test；只在使用測試 torrent / 自有內容的隔離環境執行 BT 整合測試。

## 5. 里程碑

* **M1（雲端儲存與核心）**：節點 0–4；雲端根目錄 probe、磁力／torrent 解析、登入和可持久化工作。
* **M2（可交付 MVP）**：節點 5–8；一般下載、嚴格秒傳判定、OneDrive/Google Drive、進度與取消。
* **M3（跨平台產品）**：節點 9；完整 Web UI、可觀測性、安全測試、staging 與漸進上線。
