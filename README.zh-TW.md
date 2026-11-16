# AltCmd

[简体中文](README.md) | [繁體中文](README.zh-TW.md) | [English](README.en.md) | [日本語](README.ja.md) | [Français](README.fr.md) | [Deutsch](README.de.md)

AltCmd 是一款 Windows 系統匣常駐工具，可將常用的 Alt 組合鍵對應至常見開發操作。

目前版本：**1.4.0**

## 功能

- **多語系介面：**支援簡體中文、繁體中文、英文、日文、法文和德文。預設跟隨 Windows 顯示語言，也可在「設定」中手動選擇。
- **系統匣選單：**右鍵點擊圖示可開啟設定、切換遊戲模式／登入時啟動／追蹤主控台、重新載入設定、檢查更新、查看關於資訊或結束程式。
- **快速鍵設定：**檢視、編輯、啟用／停用和刪除現有快速鍵，並管理遊戲程序清單。儲存後立即生效。
- **遊戲模式：**啟用後，當清單中的遊戲程序位於前景時，暫停快速鍵操作。新增遊戲執行檔時會自動啟用遊戲模式。
- **JSON 設定：**可在設定檔中自訂快速鍵組合和操作。

## 預設快速鍵

| 快速鍵 | 操作 |
| --- | --- |
| `Alt+C` | 複製：先嘗試 `WM_COPY`，失敗時改用 `Ctrl+C` |
| `Alt+F` | `Ctrl+F`（尋找） |
| `Alt+R` | `Ctrl+R`（重新整理／重新載入） |
| `Alt+V` | 貼上：先嘗試 `WM_PASTE`，失敗時改用 `Ctrl+V` |
| `Alt+X`、`Alt+Z`、`Alt+S`、`Alt+A` | 剪下、復原、儲存、全選 |
| `Alt+N`、`Alt+T`、`Alt+W` | 新建、開啟索引標籤、關閉索引標籤 |
| `Alt+Q` | `Alt+F4` |
| `Alt+反引號` | 在目前應用程式的其他視窗間切換 |

## 執行與建置

從原始碼執行（需要 Go 1.23 或更新版本）：

```powershell
go mod tidy
go run .
```

建置 Windows GUI 程式：

```powershell
.\build.ps1
```

輸出檔為 `AltCmd-<VERSION>.exe`。首次建置需要網路連線，以下載固定版本的 Windows 資源產生工具。

## 安裝與登入時啟動

直接執行 `AltCmd-<VERSION>.exe`，程式會安裝至 `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe`，設定目前使用者登入時啟動並執行安裝後的程式。也可在 PowerShell 執行 `.\deploy.ps1`。若要解除安裝並保留使用者設定：

```powershell
.\deploy.ps1 -Uninstall
```

執行已建置的程式不需要安裝 Go。Go 1.23 支援的最低 Windows 版本為 Windows 10／Windows Server 2016。

## 設定

設定檔位於 `os.UserConfigDir()` 下的 `AltCmd\config.json`；Windows 通常是 `%APPDATA%\AltCmd\config.json`。首次啟動時會自動建立。

`language` 可設為 `""`（跟隨系統）、`"en"`、`"zh-CN"`、`"zh-TW"`、`"ja"`、`"fr"` 或 `"de"`。建議透過「設定」視窗變更語言。

設定視窗目前只接受 `Alt+按鍵` 組合，可編輯或刪除現有項目，不能新增快速鍵。`enabled` 為布林值；停用的快速鍵不會註冊或執行。可使用「探測衝突」檢查 Windows 全域快速鍵；Windows 不會提供佔用程式名稱，且此檢查無法涵蓋應用程式內部快速鍵或其他低階鍵盤攔截。

手動編輯 JSON 後，可從系統匣選單選擇「重新載入設定」。設定視窗中的「儲存並套用」會立即套用變更。

`switch_window` 只會在目前前景應用程式所擁有的頂層視窗間切換，並非系統層級的 `Alt+Tab` 替代功能。

## 注意事項

- 部分應用程式不支援 `WM_COPY`／`WM_PASTE`，程式會改用鍵盤輸入。
- 在終端機中，複製操作回退至 `Ctrl+C` 時可能會觸發中斷。
- 對高權限視窗傳送按鍵時，可能需要以系統管理員身分執行 AltCmd。

## 授權

本專案採用 [MIT 授權](LICENSE)。
