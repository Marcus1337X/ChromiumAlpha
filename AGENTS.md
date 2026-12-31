# ChromiumAlpha 项目规则

## 项目定位

ChromiumAlpha 是编排和执行浏览器自动化任务的桌面软件。「流程编排」定义操作顺序，「参数设置」配置节点参数。运行、暂停、继续和终止均作用于当前选中的流程。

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

## 界面规范

采用 Windows 11 Fluent Design System 浅色模式。新增或修改界面前，先阅读并遵循[界面配色规范](COLORS.md)。
