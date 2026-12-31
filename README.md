# ChromiumAlpha

ChromiumAlpha 使用 Wails、Go 和 Vue 3 编排任务，通过 chromedp 控制独立的 Chrome for Testing。WebView2 负责显示客户端界面。

独立 Chrome 使用美式英语界面和英语语言偏好。自动化标签页使用美国日期与数字格式，时区为 `America/New_York`，自动切换冬夏令时。此设置不更改客户端中文界面、网络出口或地理位置。

## Windows 桌面端

双击 `build\bin\ChromiumAlpha.exe` 启动已编译的客户端。第一次在新机器上运行前，安装 Microsoft WebView2 Runtime，运行 `install-chrome.ps1`。脚本从 Google 下载指定版本 159.0.8154.112（win64），校验 SHA-256 后解压到当前用户目录。浏览器不打包进 EXE。

1. 创建流程，点击「添加节点」，从「环境控制」选择操作。新流程默认有头，点击流程列表右侧的模式按钮切换。执行期间禁止切换。
2. 主界面的运行、暂停、继续、终止控制当前流程。暂停在当前节点结束后生效，终止流程不会额外关闭浏览器。点击状态消息查看日志。
3. 「启动环境」启动独立 Chrome。同模式下复用已有实例，切换模式后再次启动会换用新实例。
4. 「暂停环境」保留当前浏览器状态，点击主界面的继续按钮执行后续节点。
5. 「终止环境」停止后续自动化操作并关闭受管浏览器。退出客户端也会关闭受管浏览器。
6. 「重置环境」清除专用配置中的浏览器缓存、Cookie 和 localStorage。运行时通过内置扩展调用 Chrome 的数据清理接口，保留原浏览器和已打开的标签页，不刷新页面。未启动时直接清理专用配置，不启动浏览器。书签、偏好设置及编排的流程保留。

## 本地数据

`%LOCALAPPDATA%\ChromiumAlpha` 下的 `flows.json` 保存流程，`run.json` 保存最近一次任务的状态和日志，`profile` 是两种模式共用的专用浏览器目录。输入参数以明文保存，请勿填写密码等敏感数据。截图仅保留在当前会话内。

## 实时预览

窗口还原尺寸为 **1080 × 768**，禁止拖动边缘缩放，支持最大化和还原。预览版与正式版共用流程、日志和 Chrome 用户目录，同一时间只启动一个客户端。

1. 关闭正式版。安装 Node.js（推荐 22.12 或更高版本）、Git、GitHub CLI 和 WebView2 Runtime，确保 `gh` 已登录。
2. 双击根目录的「启动预览.bat」。脚本检查前端依赖和指定版本的 Chrome，从 GitHub Actions 下载匹配的 Wails 开发版并缓存到 `build\bin`，然后启动本地 Vite 和桌面窗口。
3. 修改 Vue、CSS 或 JavaScript 后由 Vite 更新界面。运行按钮会执行真实的浏览器操作，编辑结果会保存到本机。仅运行 `npm run dev` 的网页没有桌面能力。
4. 关闭窗口或双击「关闭预览.bat」，停止桌面预览和 Vite。启动日志位于 `%LOCALAPPDATA%\VitePreview` 下对应项目的子目录。

## 云端构建与测试

[Windows preview 工作流](.github/workflows/preview.yml) 在 Windows 上构建两种 EXE，检查窗口尺寸、Go 绑定、Vite 热更新和浏览器流程。运行时仅监听本机回环地址。无需在本地安装 Go 或 Wails CLI。

修改 Go 后端或依赖后，推送至 `main`，等待工作流通过，再重新启动预览。正式版可从同一工作流的 `ChromiumAlpha` 产物下载。仅修改前端时，预览直接读取本地代码。需要刷新正式版时可手动触发工作流。
