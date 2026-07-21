# 實作單元：OCI CI/CD

**責任**：GitHub Actions 在每次 push／PR 驗證 Go 程式；只有 push 到 `main` 時以 SSH 部署到使用者建立的 OCI instance，並重啟既有服務。

**實作**：`.github/workflows/deploy-oci.yml`。workflow 使用 `rsync` 上傳來源、遠端執行 `go build`，再以 `sudo systemctl restart "$OCI_SERVICE_NAME"` 重啟服務。它不會建立 OCI instance、網路、systemd unit 或雲端帳戶。

**必要 GitHub Actions secrets**：`OCI_HOST`、`OCI_USER`、`OCI_SSH_PRIVATE_KEY`、`OCI_DEPLOY_PATH`、`OCI_SERVICE_NAME`、`CLOUD_DRIVE_ENV`。最後一項是完整雲端硬碟設定內容，部署時寫成權限 `0600` 的 `.env`；不得將其輸出至 log。

**測試／驗收**：每個 push 跑 `go test ./...`、`go test -race ./...` 和 `go vet ./...`。main 部署後檢查 systemd service active，並由服務的 readiness endpoint（M1）做 smoke test。首次啟用前，在 OCI 安裝 Go、rsync，建立 `OCI_DEPLOY_PATH`，並提供服務 unit；雲端硬碟設定無效時服務必須拒絕 ready。
