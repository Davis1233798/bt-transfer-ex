# Cloud Transfer（規劃階段）

這個儲存庫目前建立了以 Go 實作跨平台（Windows、macOS 瀏覽器皆可用）的雲端傳輸服務之**測試先行基線**。目標是提供使用者已獲授權內容的磁力連結／`.torrent` 匯入、伺服器端 BT 下載、雲端儲存目的地選擇，以及在內容已存在時的「BT 秒傳」體驗。

> BT 秒傳的定義是：伺服器以經驗證的 infohash 在自己的內容索引中找到完整、可存取的既有內容時，不重複從 BT swarm 下載位元組，而是建立新的使用者檔案參照並排入指定雲端的複製工作。找不到內容或檔案清單／雜湊不完整時，必須回落至一般下載流程；不得宣稱已秒傳。

詳細的產品範圍、階段、Go 開發流程與風險處理見 [開發計畫](docs/development-plan.md)，可量化的交付驗收條件見 [驗收流程](docs/acceptance-plan.md)。每個可實作單元均有自己的說明與測試對照，從 [模組索引](docs/modules/README.md) 開始閱讀。

## 必要的雲端硬碟設定

OCI instance 僅執行 API、worker 與短暫的加密暫存；任何使用者檔案、torrent 中繼資料、完成內容、工作輸出與審計匯出都必須寫入已授權的 OneDrive 或 Google Drive。部署前應依 [`config/cloud-drive.env.example`](config/cloud-drive.env.example) 設定 `CLOUD_DRIVE_PROVIDER`、根目錄 ID、OAuth client 與密鑰名稱，並將實際值放在 OCI／GitHub Secrets，絕不可提交至 Git。

## 目前可執行的測試

```bash
go test ./...
```

這些測試是實作前的領域節點契約，涵蓋來源驗證、秒傳決策、儲存目的地、工作狀態與授權邊界。下一階段才會接上 HTTP API、BT 引擎、資料庫與 Microsoft 365 / Google Drive 供應商。
