# ChromiumAlpha

ChromiumAlpha 使用 Wails、Go 和 Vue 3 编排任务，通过 chromedp 控制独立的 Chrome for Testing。WebView2 负责显示客户端界面。

## Windows 桌面端

双击 `build\bin\ChromiumAlpha.exe` 启动已编译的客户端。第一次在新机器上运行前，安装 Microsoft WebView2 Runtime，运行 `install-chrome.ps1`。脚本从 Google 下载指定版本 159.0.8154.112（win64），校验 SHA-256 后解压到当前用户目录。浏览器不打包进 EXE。

1. 创建流程，添加「打开网页」，点击节点填写完整的 HTTP 或 HTTPS 网址。
2. 根据需要添加节点。点击、输入和等待元素使用 CSS 选择器。文本和网址条件按包含关系判断，空分支直接汇合。
3. 左下角「有头 / 无头」按钮打开运行设置。默认显示 Chrome 窗口。无头模式在日志下显示最近一次页面截图。
4. 点击运行，或设置一次性本地启动时间并点击「安排任务」。定时任务需要保持客户端运行。已排期、运行和暂停中的任务均占用唯一执行权。运行使用启动时的流程快照。
5. 暂停在当前浏览器操作结束后生效，定时等待可以中途暂停。暂停后可以在原窗口操作。无头模式或断线后选择「有头接管」，按需点击「重开原网址」，核对页面后再继续。重开会重新请求网址，表单和页面临时状态可能丢失。上一步结果未知时手动重试或跳过，条件判断需重新判断。
6. 任务结束后保留同模式的浏览器供复用。切换模式时先关闭旧实例，退出客户端时关闭受管浏览器。关闭客户端会终止当前任务，不会在下次启动时自动重放。

## 本地数据

`%LOCALAPPDATA%\ChromiumAlpha` 下的 `flows.json` 保存流程，`run.json` 保存最近一次任务的状态和日志，`profile` 是两种模式共用的专用浏览器目录。输入参数以明文保存，请勿填写密码等敏感数据。截图仅保留在当前会话内。

## 构建与测试

依赖 Go 1.27.5、Wails CLI v2.17.8、Node.js 和 npm。在项目根目录运行 PowerShell：

```powershell
# 本机使用按用户安装的 Go 和 Wails
$env:Path = "$env:LOCALAPPDATA\ChromiumAlpha\go\bin;$env:USERPROFILE\go\bin;$env:Path"
.\install-chrome.ps1
# 双核开发机建议在当前终端限制 Go 编译并行度，构建完成后再运行测试
$env:GOMAXPROCS = '1'
wails build -skipbindings
$env:CHROME_TEST_EXE = "$env:LOCALAPPDATA\ChromiumAlpha\159.0.8154.112\chrome-win64\chrome.exe"
go test -p 1 -count=1 ./...
```

真实浏览器测试使用临时用户目录和本机测试页面。未设置 `CHROME_TEST_EXE` 时跳过浏览器集成测试。

## 界面预览

安装 Microsoft Edge 和 Node.js，双击「启动预览.bat」使用 Vite 热更新，双击「关闭预览.bat」停止预览。Edge 预览仅用于界面调试，不读写桌面端流程，也不启动真实浏览器任务。
