# ChromiumAlpha 项目规则

## 项目定位

ChromiumAlpha 是编排和执行浏览器自动化任务的桌面软件。「流程编排」定义操作顺序，「参数设置」配置节点参数。运行、暂停、继续和停止均作用于当前选中的流程。

## 基础技术栈

| 项目 | 技术选型 |
| --- | --- |
| 开发语言 | Go |
| 桌面框架 | Wails |
| 前端 | HTML + CSS + JavaScript + Vue 3 |
| 流程编排 | Vue Flow |
| 浏览器控制 | chromedp（CDP） |
| 浏览器 | Chrome for Testing（独立运行） |
| 数据存储 | JSON 文件 |
| 开发环境 | AWS EC2 Windows Server 2022（2 核 CPU，4 GB 内存） |
| 编译方式 | Wails 原生编译 EXE |

## 开发原则

- 按职责划分模块，复杂功能使用独立目录。
- 保持模块低耦合，限制变更范围，控制文件规模，避免过度拆分。

## 编译与测试

- 日常改动只验证受影响的功能。纯界面调整优先使用热更新和轻量检查。云端集成测试默认运行一轮，仅排查偶发故障时按需重复。
- 编译、打包和复杂测试统一通过 GitHub Actions 执行，包括浏览器集成测试和端到端测试。
- 本地仅进行低资源占用的简单检查与测试，如格式检查、静态分析和小范围单元测试。
- 本地测试不得弹出或切换窗口、抢占焦点、控制鼠标键盘，或干扰用户正在使用的应用。

## 界面规范

采用 Windows 11 Fluent Design System 浅色模式。新增或修改界面前，先阅读并遵循[界面配色规范](COLORS.md)。

新增或修改节点、参数设置和相关提示时，先查阅[参数组件与规范](components/parameters/README.md)，遵循[文案规范](components/parameters/COPY.md)和[布局规范](components/parameters/LAYOUT.md)。只展示当前操作的真实参数，常用项平铺，保留留白。面板不放控件示例，不重复解释标签和操作。
