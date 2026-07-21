# 建構指南：下一位執行者的起點

本文件將目前的「規劃與領域契約」階段轉化為可執行的建構順序。請勿直接跳到 BT 引擎或前端：**雲端硬碟可用性與持久化邊界必須先完成**，因為 OCI instance 的本機磁碟不可保存使用者資料。

## 0. 先讀取與不可違反的規則

1. 讀取 `README.md`、`docs/development-plan.md`、`docs/acceptance-plan.md` 和 `docs/modules/README.md`。
2. 每個行為先更新其對應的 `*_test.go`，使測試失敗，再寫最小實作使其通過；模組與測試對照在 `docs/modules/README.md`。
3. 所有使用者檔案、`.torrent` metainfo、完成內容、工作輸出和審計匯出必須寫入指定的 OneDrive 或 Google Drive 根資料夾。PostgreSQL 只存 metadata／遠端 object ID；OCI 本機只能保存加密 scratch，並在 `LOCAL_SCRATCH_TTL` 到期後刪除。
4. 僅處理使用者擁有或已獲授權的內容。不得建立公開侵權內容搜尋、推薦或目錄。
5. BT 秒傳只可在 infohash、檔案 manifest、完整性、可讀性與使用者授權均經驗證時使用；否則走一般下載。

## 1. 本機開發前置條件

* Go 1.24+。
* Docker / Docker Compose（下一步新增 PostgreSQL integration tests 時使用）。
* Microsoft 365 developer tenant 與 Google Cloud test project，各準備一個專用測試資料夾；禁止使用個人正式根目錄。
* 僅包含自有內容的單檔與多檔測試 torrent。

從儲存庫根目錄執行：

```bash
cp config/cloud-drive.env.example .env
# 在本機安全地填入測試用的 provider、root ID、OAuth client 與 token secret 名稱。
go test ./...
go test -race ./...
go vet ./...
```

`.env` 不可提交。開始 API 前，加入設定載入器，將 `.env` 轉換為 `core.CloudDriveConfig`，並在 `core.ValidateCloudDrive` 失敗時讓 readiness 回傳失敗。

## 2. 第一個可建構的垂直切片：雲端硬碟基礎

依此順序完成，不要先建立永久 local repository：

1. 新增 `internal/config`，從 environment 載入 `CLOUD_DRIVE_PROVIDER`、`CLOUD_DRIVE_ROOT_ID`、OAuth client 與 `LOCAL_SCRATCH_*`。對空值、未知供應商與不安全 scratch 設定寫 table-driven tests。
2. 新增 `internal/storage` 的 provider-neutral `Drive` interface，例如 `ProbeRoot`、`Put`、`Get`、`Delete` 和 `Stat`；任何持久物件回傳 `provider`、`remoteObjectID`、checksum、size。
3. 先以 `httptest.Server` 為 OneDrive Graph adapter 寫 contract tests：root probe、建立資料夾、分段上傳、下載、429 retry、checksum 不符與不洩漏 OAuth token。
4. 用相同 interface 為 Google Drive adapter 重複上述 contract tests。只有兩者都通過時才允許來源 intake 啟用。
5. 新增受 TTL 管理的加密 scratch manager；test 必須證明它不能成為 persistent repository，且 worker crash／cancel 後會清理。
6. 新增 PostgreSQL migration：只保存雲端 object reference 與 job metadata，絕不保存檔案 blob。

完成此切片的條件是：服務在雲端根目錄不可讀寫時不 ready；寫入測試物件後可由遠端 object ID 讀回，OCI local data directory 沒有持久內容。

## 3. 後續建構順序

### A. API、帳戶與工作骨架

建立 `cmd/api`、health/readiness endpoint、PostgreSQL repositories、登入與 session。所有工作建立請求須帶 idempotency key。先為 tenant isolation、session rotation、CSRF、OAuth token 加密與 API 不回傳 token 寫測試。

### B. 來源 intake

擴充 `internal/core/source.go`：解析 magnet v1/v2 和 `.torrent` metainfo、規範化 infohash、限制輸入大小／檔名。來源快照以 `Drive.Put` 寫入雲端；解析或寫入失敗不得建立 BT job。

### C. BT worker 與雲端持久化

將 BT worker 作為獨立 process。piece 只可在 hash 驗證後由 scratch 直接傳到 `Drive`；不得累積完成檔於 OCI。實作 pause/resume/cancel、配額、retry、worker restart recovery 與 cleanup。所有整合測試只用自有 swarm。

### D. 內容目錄與秒傳

以 infohash + manifest checksum 建立內容目錄，目錄內容指向雲端物件。呼叫 `core.DecideTransfer` 前驗證完整性、可讀性及存取權。命中時建立使用者雲端物件參照／copy 工作，未命中時才啟動 BT worker；必須記錄可稽核的決策證據。

### E. Web UI 與交付

建立 React/TypeScript SPA，以 REST + SSE 顯示工作與進度；完成 keyboard、accessibility 和 Windows/macOS browser E2E。保持 `.github/workflows/deploy-oci.yml` 的 validation job，並將 GitHub secrets 設為 `OCI_HOST`、`OCI_USER`、`OCI_SSH_PRIVATE_KEY`、`OCI_DEPLOY_PATH`、`OCI_SERVICE_NAME`、`CLOUD_DRIVE_ENV`。服務 unit 由 OCI 管理者預先建立；推送 `main` 才會部署。

## 4. 合併與發布檢查

每一個 PR 至少執行：

```bash
go test ./...
go test -race ./...
go vet ./...
git diff --check
```

新核心套件的 statement coverage 不低於 85%。合併前再執行 adapter contract tests、PostgreSQL integration tests、Playwright E2E、依賴／容器掃描。production 前依 `docs/acceptance-plan.md` 完成 AC-00 至 AC-09 的證據；尤其要確認雲端硬碟、重試、取消、秒傳回落和 OCI restart。
