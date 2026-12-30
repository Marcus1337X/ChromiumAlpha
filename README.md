# ChromiumAlpha

使用 Vue 3、原生 CSS 和 SVG 构建的 Windows 11 风格桌面界面。

在 Windows 上安装 Microsoft Edge 与带 npm 的 Node.js（推荐 22.12 或更高版本），双击「启动预览.bat」。首次启动会安装缺失的依赖。保存源文件后，Vite 自动更新预览。双击「关闭预览.bat」停止服务。

- `App.vue` 定义界面布局，`components/TitleBar.vue` 定义标题栏和窗口按钮。
- `preview/` 负责启动 Edge App 窗口、连接 Vite 热更新通道，并通过 Win32 控制窗口。还原尺寸为 1024 × 640 像素。
- `npm run dev` 仅启动网页开发服务。请使用批处理入口测试桌面窗口控制。
