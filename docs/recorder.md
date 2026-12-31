# 等待操作与元素拾取接入记录

首批接入仅含「时间等待」「页面加载」「元素出现」「元素消失」。后两项复用同一个拾取组件。测试代码中的鼠标输入只在 CI 测试页使用。没有新增业务点击、输入、清空或整段录制节点。

## 调用路径与数据

- [工作区](../components/FlowWorkspace.vue) 通过 Wails 的 App.Load、Save 存取 flows.json。原节点保持原格式。新目标写在 node.element，包含版本 2、生成器版本、来源及路径、作用域、身份、一条主规则和最多两条备用规则。读取后在测试定位及执行前校验。未知规则版本不执行。
- [ElementTarget](../components/parameters/ElementTarget.vue) 通过 [App.ElementTask](../picker.go) 锁定当前步骤的请求令牌，和流程任务互斥。切换步骤、关闭面板、切换流程时注销并取消。成功后一次性替换目标。取消或失败不覆盖。单次拾取最长 90 秒。
- [浏览器管理器](../internal/browser/manager.go) 为拾取单独使用 picker-profile 有头实例。仅列出该实例里的 HTTP(S) 页面。多页时明确选取 target，临时 session 用 WithDetachOnCancel 保留原页。目标隐藏、文档变化、执行上下文失效或超时会使拾取失效。执行只在流程的自动化标签页中查找。两个实例的重置操作互不影响。
- [CDP 适配](../internal/element/world.go) 使用 Page.getFrameTree、Page.createIsolatedWorld、DOM.enable、Overlay.enable 和 Overlay.setInspectMode。监听 inspectNodeRequested、inspectModeCanceled 及文档变化。退出时 mode 为 none，同时传入 Chrome 需要的 highlightConfig。DOM.describeNode、DOM.resolveNode 和 Runtime.callFunctionOn 把真实节点交给当前文档的隔离环境。目标高亮 450 毫秒后复核。对象组释放时清除临时节点。
- [定位器](../internal/element/locator.js) 用同一引擎完成拾取反查、测试和回放。等待保留直接命中的对象。身份信息使用标签、类型、角色、关联文字、名称、稳定标识等。标签文字只作证据，不声称是完整的无障碍名称。查询必须位于原来的来源、路径、表单或业务行。无法可靠识别、冲突、同名歧义均拒绝。URL 不保存查询串或片段，不能区分仅通过这些字段切换且身份完全相同的页面。
- [执行器](../engine.go) 调用 [时间与页面等待](../internal/steps/wait.go) 或 [元素等待](../internal/element/wait.go)。流程停止通过上下文取消。时间等待的暂停即时保留剩余时长，其余等待遵循原有节点间暂停规则。元素等待每 150 毫秒检查一次，5 秒共用一个截止时间，不滚动、不聚焦、不写入。隐藏仍算存在，允许明确记录初始未出现。

## 上游与可重复构建

[DevTools Frontend 固定提交](https://github.com/ChromeDevTools/devtools-frontend/tree/ce43d32f95704058b19f2a15bc27464838851d38/front_end/panels/recorder/injected) 为 `ce43d32f95704058b19f2a15bc27464838851d38`。此提交为独立选定的源码版本，未证明与 Chrome 159 内置面板完全同版。

上游 injected.ts → RecordingClient → SelectorComputer.getSelectors → 各类选择器生成方法。核对 injected/BUILD.gn、selectors/CSSSelector.test.ts 和面板 injected.test.ts。[适配器](../internal/element/recorder.js) 直接调用上游 CSS、XPath、ARIA、Text、Pierce 生成器。默认七个属性按原顺序。额外尝试同一 CSS 算法的 name、aria-label 配置和非优化 XPath，按实际反查去重。候选种类由 kind 表示，XPath 保留原表达式，不再加面板的 xpath/ 前缀。

| 类型 | 生成与回放 |
| --- | --- |
| CSS | 上游生成。按开放式影子根逐段 querySelectorAll，和原作用域求交后验证 |
| XPath | 上游生成。单段 document.evaluate 快照，校验作用域和身份 |
| ARIA | 用 Chrome 命令行 API 提供的 getAccessibleName、getAccessibleRole 在隔离环境中按名称和角色逐段精确匹配 |
| Text | 上游最短文本及 textQuerySelectorAll。跳过输入类控件和敏感文字 |
| Pierce | 上游 computePierceSelector 和 queryPierceSelectorAll，保留路径分段 |
| iframe、开放式 Shadow DOM | 按顺序保存宿主链。仅在对应文档和开放式组件内匹配 |
| 封闭式 Shadow DOM、Canvas | 不定位内部对象。未知规则拒绝执行 |

[框架路由](../internal/element/frames.go) 按页面上的框架宿主匹配 Chrome 返回的 FrameID。同进程框架使用各自的隔离上下文，跨进程框架按目标 ID 自动附加独立会话。拾取中框架树变化会取消本次请求，重新拾取时再附加。刷新后重新解析宿主链。拾取和视口内测试逐层检查框架遮挡。执行等待只检查 DOM 存在性，框架丢失不视为元素消失。

测试定位可选[局部预览](../internal/element/preview.go)，整块区域像素化，敏感控件另行覆盖。预览仅用于本次查看，不写入流程。精确规则全部未命中时，仅在原范围内按稳定标识、名称及标签给出至多三条建议，排除冲突并标出在所属视口的大致位置。建议不参与执行。

[上游目录](../internal/element/upstream) 收录同一固定提交的 Recorder 选择器及其依赖，Text 和 Pierce 仅调整模块引用路径。Chromium 源码遵循 BSD-3-Clause，Puppeteer 的 PierceQuerySelector、TextContent 和 TextQuerySelector 遵循 Apache-2.0。构建使用 package-lock.json 中的 Rolldown，将两份许可全文附在生成脚本中。运行无需打开 DevTools 或下载选择器。升级时核对源码、依赖、文件头、默认属性和候选形状，更新 revision 及校验值，再验证新旧目标。

[Windows Actions](https://github.com/Marcus1337X/ChromiumAlpha/actions/runs/52926453146) 使用 Windows Server 2022、Node 24、Go 1.27.5、Wails 2.17.8、chromedp 0.25.0、cdproto 0.162.7、Chrome for Testing 159.0.8154.112，实测 CDP 1.3。先运行 npm ci 与 npm run build，prebuild 打包 recorder.gen.js 和 queries.gen.js，Go embed 把生成器和独立查询脚本嵌入应用。设置 CHROME_TEST_EXE 后运行以下检查。

```powershell
go test -p 1 -count=1 -timeout 180s -v ./internal/element
go test -p 1 -count=1 -timeout 180s ./internal/browser ./internal/steps .
```

生成脚本 SHA-256 为 `48a9def5fcaea08c7c994b72acb8ecafba14f0b9912bcc650205a1cae4d672bb`，查询脚本 SHA-256 为 `945b9b504fbf79850c0f66c545d8eea94878e3a09fd19e63598cfa37e825d0f3`。首次[接入验证](https://github.com/Marcus1337X/ChromiumAlpha/actions/runs/52922561391) 对搜索按钮生成 CSS `[data-testid='search']` 和 XPath `//*[@data-testid="search"]`，在真实文档中反查并重载验证。清洁构建使用本地上游源码。编译、真实浏览器测试仅在云端运行。

## 验收记录

[测试页](../internal/element/testdata.html) 通过 httptest 回环服务提供。下列结果按当前等待范围记录，未覆盖的动作不计作通过。

[拾取环境集成测试](../picker_test.go) 已通过。重复打开复用同一窗口，关闭后重开保留测试站点的持久 Cookie 和 localStorage。两页并存时可选取并测试第二页。重置后两页均返回起始页，浏览器实例保留，测试站点的 Cookie 和 localStorage 清空，同时运行的流程环境数据未改变。缓存清理由原有 Chrome browsingData 接口执行，未单独测量磁盘缓存命中率。

| 用例 | 结果与限制 |
| --- | --- |
| T01 | 部分。验证 SVG 命中后上游生成按钮规则，业务计数为零。等待节点保留实际观察对象，无自动提升到按钮的要求 |
| T02 | 拾取链接、表单按钮无业务事件。退出检查后测试页点击只提交一次 |
| T03 | Esc、主动取消和刷新有真实 Chrome 用例。组件测试验证取消后丢弃迟到结果，切换步骤未手工验证 |
| T04 | 输入框定位不改变焦点或内容。关联标签到输入框的动作修正不在本次范围 |
| T05 | 真实拾取后 JSON 往返，修改 ID 和 class 后由备用规则找回。另测 App.Save、Load 和刷新后执行 |
| T06 | A102 重排后仍可定位，移除后报范围丢失 |
| T07 | 重复按钮缺乏唯一证据时拒绝 |
| T08 | 主标识复用时报告身份冲突 |
| T09、T10、T11 | 不在此次范围。等待不发送点击、聚焦和输入 |
| T12 | 隐藏仍存在，移除才成功。初始缺失有记录，断线不报消失 |
| T13 | 同源和跨进程 iframe 内外各嵌套一层开放式影子根。验证原生拾取、刷新、遮挡、宿主移除，另测滚动容器内 125% 缩放的 srcdoc 框架和封闭式根拒绝 |
| T14 | 不在此次范围。无业务点击发送 |
| T15 | 连续取消 50 次后可再次拾取，正常点击只触发一次。未直接测量浏览器内部对象数 |
| T16 | 检查序列化目标不含测试表单值或会话句柄。页面可见业务文字仍可能包含隐私，未做全面隐私审计 |
| T17 | 本次改为 20 次重载后延迟插入目标，交替使用 CSS 和 XPath 等待，业务事件均为零。未执行搜索提交流程 |
| T18 | 中文、引号、方括号、反斜杠的测试属性经真实拾取和 JSON 往返验证 |
| R01 | 云端清洁构建，生成器本地嵌入。未做机器断网启动测试 |
| R02 | 真实上游双路径验证。移除生成器时拒绝新拾取，可复用已有目标 |
| R03 | 未手工对照原生 DevTools Recorder，见下方步骤 |
| R04 | CSS、XPath、ARIA、Text、Pierce 各自单独重载回放，拒绝错误段数和未知类型 |
| R05 | 去掉测试属性后通过备用路径找回，行丢失另有覆盖 |
| R06 | 既有节点和新版目标可加载，未知版本拒绝。未跨实际升级版本验证 |
| R07 | 刷新取消、断线和页面全局隔离已验证。未覆盖快速切换标签页的所有时序 |
| R08 | 五类规则均经过真实页面反查。另测失效规则的候选仅用于提示，输入框预览不改变焦点或内容 |

### 手工对照方法

在独立测试机以 HTTP 提供 testdata.html。使用同版本有头 Chrome，在 DevTools Recorder 中保留默认属性、启用全部选择器，依次记录测试属性按钮、普通链接、关联标签、两个同名行按钮。导出后对照类型、路径段、元素身份及行键。比较时区分本项目跳过的类型和额外备用规则。此步骤需要操作 DevTools 窗口，按项目规则未占用本地桌面执行。
