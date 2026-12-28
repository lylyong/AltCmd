# AltCmd

[简体中文](README.md) | [繁體中文](README.zh-TW.md) | [English](README.en.md) | [日本語](README.ja.md) | [Français](README.fr.md) | [Deutsch](README.de.md)

AltCmd 是一个 Windows 常驻托盘工具，用于把常用快捷键习惯从 Alt 组合映射到常见开发动作。

当前版本：**1.5.4**

## 版本说明

- **1.5.4**：修正手工开启游戏模式时绑定按键仍被拦截的问题，关闭模式后恢复快捷键映射。
- **1.5.3**：修正应用内窗口切换逻辑，按稳定顺序循环切换当前应用的所有可切换窗口。
- **1.5.1**：托盘菜单新增项目主页和作者主页入口。
- **1.5.0**：设置界面支持简体中文、繁体中文、英语、日语、法语和德语；改进构建脚本以同步各语言 README 中的版本号。
- **1.4.0**：新增检查更新功能，可发现新版本并提示用户。
- **1.3.0**：新增 `Alt+N` 新建快捷键；旧配置升级时自动补齐缺失的默认快捷键。
- **1.2.3**：设置窗口新增游戏名单查看和删除功能；关于窗口支持复制 QQ 群号和打开项目主页。
- **1.2.2**：关于窗口新增可点击的 QQ 群入口。
- **1.2.1**：可从设置窗口添加游戏程序到名单，在指定游戏前台时暂停快捷键映射。
- **1.2.0**：新增 `Alt+R` 刷新快捷键，并集中管理应用版本号。
- **1.1.0**：修正独立按下 Alt 键时的系统菜单行为，并修复快捷键启用状态切换。
- **1.0.2**：托盘菜单新增“关于”入口。
- **1.0.1**：修正构建与部署方式，启动时不再弹出控制台；追踪终端改为按需显示。
- **1.0.0**：首个正式版本，提供托盘运行、快捷键映射、配置和开机启动等基础功能。

注：当前仓库记录中未找到独立的 **1.5.2** 版本变更。

## 已实现能力

- 多语言界面：支持简体中文、繁体中文、英语、日语、法语和德语；默认跟随 Windows 显示语言，也可在“设置”中手动选择
- 托盘常驻：右键托盘图标可打开“设置”、开关游戏模式、开机自启动和追踪终端显示、重载配置、检查更新、查看关于信息、打开项目主页或作者主页，或退出
- 图形化设置：查看、编辑、启用/禁用和删除已有快捷键，选择界面语言并设置其他选项；保存后立即生效。使用 Windows 内置控件，无额外 GUI 依赖，适用于 Windows 10/11
- 游戏模式：托盘中手动开启后，AltCmd 不拦截任何绑定按键，原始键盘事件直接传给前台程序；可在设置窗口添加游戏 `.exe`，添加时会自动开启游戏模式。关闭游戏模式后恢复快捷键映射
- 配置模式：通过 JSON 配置文件自定义热键组合与动作
- 开机自启动：配置项控制，也可通过托盘菜单即时切换

## 默认动作

- `Alt+C` -> 复制：先尝试 `WM_COPY`，失败回退 `Ctrl+C`
- `Alt+F` -> `Ctrl+F`（查找）
- `Alt+R` -> `Ctrl+R`（刷新/重新加载）
- `Alt+V` -> 粘贴：先尝试 `WM_PASTE`，失败回退 `Ctrl+V`
- `Alt+X` -> `Ctrl+X`
- `Alt+Z` -> `Ctrl+Z`
- `Alt+S` -> `Ctrl+S`
- `Alt+A` -> `Ctrl+A`
- `Alt+N` -> `Ctrl+N`（新建）
- `Alt+T` -> `Ctrl+T`
- `Alt+W` -> `Ctrl+W`
- `Alt+Q` -> `Alt+F4`
- `Alt+反引号` -> 切换当前应用的其他窗口

## 运行

```powershell
go mod tidy
go run .
```

启动后会进入托盘常驻，控制台仅用于日志输出。
托盘菜单中的“显示追踪终端”可显示或隐藏日志控制台，默认关闭；此设置会保存到用户配置中。隐藏从已有终端启动的程序时，只会让 AltCmd 脱离该终端，不会隐藏或关闭用户正在使用的终端窗口。
追踪终端运行在独立进程中，关闭该窗口不会退出 AltCmd；也可使用托盘菜单中的“显示追踪终端”关闭或重新打开日志窗口。日志保存在用户配置目录下的 `AltCmd.log`。

## 构建

```powershell
.\build.ps1
```

构建使用 Windows GUI 子系统，启动时不会弹出控制台窗口；追踪终端仅在托盘菜单中手动开启时显示。脚本读取 `VERSION`，自动生成程序和 Windows 文件属性所需的版本信息，并输出 `AltCmd-<VERSION>.exe`。首次构建会下载固定版本的 Windows 资源生成工具。也可通过 `.\build.ps1 -OutputPath "$env:TEMP\AltCmd.exe"` 指定输出位置。

## 部署与开机启动

直接运行 `AltCmd-<VERSION>.exe` 即可完成部署，无需 Go 或部署脚本：程序会在首次启动时生成用户配置，将自身安装到固定路径 `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe`，开启当前用户登录时自启动并启动已安装的程序。默认配置启用自启动；可通过托盘菜单关闭。追踪终端默认隐藏。

也可以在 Windows PowerShell 中从项目目录运行部署脚本：

```powershell
.\deploy.ps1
```

脚本会检测 Windows 版本和 Go 版本，在项目目录生成带版本号的 `AltCmd-<VERSION>.exe`，然后以固定名称 `AltCmd.exe` 安装到当前用户的 `%LOCALAPPDATA%\Programs\AltCmd`，设置当前用户登录时启动，并立即运行程序。
重新部署时，脚本会先关闭从该安装路径运行的 AltCmd，再替换并启动新版本；从其他路径运行的实例不会被关闭。卸载时也会先关闭安装目录中的实例。

- **构建时**：运行构建或部署脚本的电脑需要安装 Go 1.23 或更高版本；脚本会检查 Go 版本。首次构建需要网络连接以下载固定版本的 Windows 资源生成工具。

- **运行时**：生成的 `AltCmd-<VERSION>.exe` 是独立可执行文件，目标电脑不需要安装 Go；安装后的程序名固定为 `AltCmd.exe`。
- **Windows 版本**：使用 Go 1.23 构建的程序，Go 官方支持的最低 Windows 版本是 Windows 10 / Windows Server 2016。脚本也因此只允许在这些版本及更新版本上部署。更早的 Windows 版本不在此工具链的支持范围内。

因此，“运行程序不需要 Go”不等于“可以在任意旧版 Windows 上运行”：运行时 Windows 支持范围仍受构建所用 Go 工具链限制。

卸载程序并移除自启动项（保留用户配置）：

```powershell
.\deploy.ps1 -Uninstall
```

AltCmd 是需要访问当前用户桌面并显示托盘图标的交互式程序，因此使用当前用户的 `HKCU\...\Run` 注册表项在登录时启动；Windows 10 和 11 使用相同方式。Windows 服务运行在非交互会话中，不适合托盘程序，也不能替代用户登录后的启动。

## Windows Defender 误报与开发环境配置

当前构建脚本不会对程序添加 Authenticode 数字签名，而程序确实包含写入当前用户 `HKCU\...\Run` 的开机自启动功能。因此，Windows Defender 对当前未签名版本报出 `Behavior:Win32/Persistence.A!ml` 等行为启发式告警，是可能出现的预期现象，并不自动表示程序感染；但仅凭告警也不能断定一定是误报。

AltCmd 是开源软件，但开源本身不代表不能签名。目前项目尚未配置发布签名。开源项目可以申请 [SignPath Foundation](https://signpath.org/) 的免费代码签名服务；是否符合资格需由该服务审核，AltCmd 目前尚未接入。数字签名有助于验证发布者和文件完整性，但不能保证 Defender 不再告警，也不能替代安全检查。

构建输出默认在项目根目录，文件名为 `AltCmd-<VERSION>.exe`；首次运行和 `.\deploy.ps1` 还会将程序安装到 `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe`，开机自启动使用该安装副本。

如遇到告警，可按以下方式处理：

- 在 Windows 安全中心的“保护历史记录”查看检测名称和受影响的文件路径，并确认程序来自项目的官方 GitHub Release，或由你自己从可信源码构建。
- 更新 Defender 安全情报并重新扫描。若确认来源可信但仍被检测，可将文件提交至 [Microsoft Security Intelligence 文件分析](https://www.microsoft.com/en-us/wdsi/filesubmission)；等待分析或检测更新后，再从官方来源获取或重新构建。
- 无法核实文件来源时不要运行。不要为消除提示而关闭防护或将整个项目、安装目录加入排除项。

开发时如需将构建产物与源码分开，可指定独立输出目录：

```powershell
.\build.ps1 -OutputPath "$env:TEMP\AltCmd-dev-build\AltCmd.exe"
```

构建脚本会创建指定的输出目录。无论从哪个位置运行，都建议先检查来源并扫描文件；本程序和部署脚本不会自动更改 Defender 设置。

## 配置文件

程序使用 `os.UserConfigDir()`，在 Windows 上通常是：

`C:\Users\<用户名>\AppData\Roaming\AltCmd\config.json`

程序首次启动会自动生成该文件。

示例：

```json
{
	"config_version": 3,
	"game_mode_enabled": false,
	"auto_start": true,
	"show_console": false,
	"language": "",
	"game_processes": [
		"valorant.exe",
		"cs2.exe"
	],
	"hotkeys": [
		{ "combo": "Alt+C", "action": "copy", "enabled": true },
		{ "combo": "Alt+F", "action": "find", "enabled": true },
		{ "combo": "Alt+R", "action": "refresh", "enabled": true },
		{ "combo": "Alt+V", "action": "paste", "enabled": true },
		{ "combo": "Alt+X", "action": "cut", "enabled": true },
		{ "combo": "Alt+Z", "action": "undo", "enabled": true },
		{ "combo": "Alt+S", "action": "save", "enabled": true },
		{ "combo": "Alt+A", "action": "select_all", "enabled": true },
		{ "combo": "Alt+N", "action": "new", "enabled": true },
		{ "combo": "Alt+T", "action": "new_tab", "enabled": true },
		{ "combo": "Alt+W", "action": "close_tab", "enabled": true },
		{ "combo": "Alt+Q", "action": "close_window", "enabled": true },
		{ "combo": "Alt+BACKTICK", "action": "switch_window", "enabled": true }
	]
}
```

支持的 `action`：

- `copy`
- `find`
- `refresh`
- `paste`
- `cut`
- `undo`
- `save`
- `select_all`
- `new`
- `new_tab`
- `close_tab`
- `close_window`
- `switch_window`

`combo` 语法示例：

- `Alt+C`
- `Alt+F4`
- `Alt+BACKTICK`

“设置”窗口目前只接受 `Alt+按键` 组合，只能编辑或删除已有快捷键，不能新增快捷键。可在窗口底部选择“跟随系统”或手动选择界面语言；语言保存在配置文件的 `language` 字段中，空字符串表示跟随 Windows 显示语言。`enabled` 是互斥的布尔状态：`true` 表示启用，`false` 表示禁用；禁用的快捷键不会注册，也不会执行。点击“探测冲突”可检查 Windows 已注册的全局热键，并在列表中标出冲突项；Windows 不提供查询占用软件名称的接口，探测也无法发现应用内部快捷键或其他低层键盘钩子冲突。手动修改 JSON 后可用托盘菜单 `重载配置` 立即生效；在设置窗口点击“保存并应用”则会保存并立即生效。

旧版配置会在首次启动时自动升级：若尚未配置 `Alt+F`、`Alt+R` 或 `Alt+N`，程序会分别添加查找、刷新或新建快捷键；已有的对应快捷键配置会保留。

设置窗口会显示当前游戏进程名单，可添加或删除项目；添加游戏时会自动开启游戏模式。托盘中手动开启游戏模式时，所有绑定的 Alt 快捷键都会释放并原样传给前台程序；关闭后恢复映射。名单保存在用户配置中。

`switch_window` 会在当前前台应用的同进程顶级窗口之间循环切换，效果接近 macOS 的应用内窗口切换；它不是系统级的 `Alt+Tab` 替代。

## 自启动说明

- `auto_start=true` 时，写入注册表：
	`HKCU\Software\Microsoft\Windows\CurrentVersion\Run\AltCmd`
- `auto_start=false` 时，删除该项

## 注意事项

- 在某些软件中，`WM_COPY/WM_PASTE` 不被支持，会回退到键盘注入。
- 复制回退到 `Ctrl+C` 时，在终端窗口可能触发中断。
- 向高权限窗口发送按键时，可能需要以管理员权限运行本程序。

## 许可证

本项目使用 [MIT 许可证](LICENSE)。
