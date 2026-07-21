# 模組索引與測試追蹤

每個實作單元有獨立文件，文件中的「測試」欄位是其唯一的初始 Go 測試入口。新增行為時，先在對應測試檔加入失敗案例，然後才更新實作與文件。整合、contract 和 E2E 測試會在該實作單元可獨立通過後才加入。

| 模組 | 實作單元文件 | 初始測試 |
| --- | --- | --- |
| 儲存基礎 | [雲端硬碟政策](cloud-drive-policy.md) | `internal/core/storage_policy_test.go` |
| 來源匯入 | [Magnet／torrent intake](source-intake.md) | `internal/core/source_test.go` |
| BT 秒傳 | [內容目錄決策](instant-transfer.md) | `internal/core/instant_test.go` |
| 雲端目的地 | [供應商選擇](destination.md) | `internal/core/destination_test.go` |
| 工作編排 | [狀態機](job-lifecycle.md) | `internal/core/job_test.go` |
| 帳戶邊界 | [存取規則](access-control.md) | `internal/core/access_test.go` |
| 交付 | [OCI CI/CD](oci-cicd.md) | `.github/workflows/deploy-oci.yml` 的 workflow lint／staging smoke test（M1） |
