# 驗收流程

## 前置環境

準備獨立 staging、兩個測試帳戶、Microsoft 365 OneDrive 與 Google Drive 測試租戶／資料夾、PostgreSQL，以及由團隊自行製作的合法測試 torrent（至少含多檔案與單檔案案例）。持久測試檔必須放在雲端硬碟，不能以 OCI 本機或 S3 替代。驗收期間禁止使用未獲授權的公開內容。

## 驗收案例

| ID | 情境與步驟 | 預期結果 |
| --- | --- | --- |
| AC-00 | 以 OneDrive 與 Google Drive 各設定一個專用根資料夾，啟動 API，並檢查 OCI 本機磁碟與雲端物件清單。 | 根資料夾不可讀寫時 API 不 ready；所有持久檔案在雲端且具 provider/object ID，本機只留逾時會清除的加密 scratch。 |
| AC-01 | 在 Windows Chrome、macOS Safari 登入，建立來源並查看工作。 | UI 可用、鍵盤可操作，兩平台顯示相同工作狀態。 |
| AC-02 | 提交有效 magnet、有效 `.torrent`、以及格式錯誤的來源。 | 前兩者建立來源快照；錯誤輸入於下載前被拒絕且有可理解錯誤。 |
| AC-03 | 對目錄中不存在的合法 infohash 建立工作。 | 工作決策為一般下載，進度從 BT worker 回報，完成後檔案雜湊吻合。 |
| AC-04 | 預先放入完整且可讀、檔案清單一致的測試內容，再用相同 infohash 建立工作。 | 決策為秒傳；不建立新的 BT download，建立新的使用者參照並傳送至目的地。 |
| AC-05 | 使用相同 infohash，但內容不完整、清單不一致或帳戶無權存取。 | 絕不可標記秒傳；改走下載或明確拒絕。 |
| AC-06 | 分別授權 OneDrive 和 Google Drive，選擇資料夾、傳送多檔案內容，並在中途注入一次 429/5xx。 | 檔案在正確資料夾、大小與 checksum 正確；依退避策略恢復且不重複建立檔案。 |
| AC-07 | 取消、重送同一 idempotency key、重啟 worker，並使兩個相同請求競爭。 | 狀態轉換合法；無重複下載／上傳；已取消工作不再繼續。 |
| AC-08 | 嘗試讀取另一使用者的工作、目的地或 OAuth token。 | 收到 403/404；token 不出現在 API、瀏覽器儲存、審計或應用日誌。 |
| AC-09 | 推送至 PR 分支及 `main`，檢查 GitHub Actions 與 OCI systemd journal。 | 每次 push 執行 Go checks；僅 `main` 會 SSH 部署、寫入權限 0600 的雲端硬碟設定、重啟既有服務並確認 active。 |

## 通過門檻與證據

* AC-00 至 AC-09 全數通過，並附測試帳戶、工作 ID、雜湊與截圖／自動化報告。
* CI 必須通過 `go test ./...`、`go test -race ./...`、`go vet ./...`；核心套件覆蓋率至少 85%。
* E2E 在 Windows 與 macOS 的指定瀏覽器組合各成功一次；壓力與安全掃描無 blocker / critical 漏洞。
* 上線前完成備份還原與 worker 故障演練，確認可追蹤每次來源、秒傳決策和雲端寫入。
