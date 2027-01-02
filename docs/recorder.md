# 等待操作与元素拾取接入记录

「元素出现」「元素消失」「输入文本」「清空文本」共用元素拾取组件。文本操作也可直接使用网页当前焦点。单个按键和组合按键通过 [键盘执行器](../internal/steps/keyboard.go) 发送到流程网页。

## 调用路径与数据

- [工作区](../components/FlowWorkspace.vue) 通过 Wails 的 App.Load、Save 存取 flows.json。原节点保持原格式。新目标写在 node.element，包含版本 2、生成器版本、来源及路径、作用域、身份、一条主规则及去重后的备用规则。读取后在测试定位及执行前校验。未知规则版本不执行。
- [ElementTarget](../components/parameters/ElementTarget.vue) 通过 [App.ElementTask](../picker.go) 锁定当前步骤的请求令牌，和流程任务互斥。切换步骤、关闭面板、切换流程时注销并取消。成功后一次性替换目标。取消或失败不覆盖。单次拾取最长 90 秒。
- [浏览器管理器](../internal/browser/manager.go) 为拾取单独使用 picker-profile 有头实例。仅列出该实例里的 HTTP(S) 页面。多页时明确选取 target，临时 session 用 WithDetachOnCancel 保留原页。目标隐藏、文档变化、执行上下文失效或超时会使拾取失效。执行只在流程的自动化标签页中查找。两个实例的重置操作互不影响。
- [CDP 适配](../internal/element/world.go) 使用 Page.getFrameTree、Page.createIsolatedWorld、DOM.enable、Overlay.enable 和 Overlay.setInspectMode。监听 inspectNodeRequested、inspectModeCanceled 及文档变化。退出时 mode 为 none，同时传入 Chrome 需要的 highlightConfig。DOM.describeNode、DOM.resolveNode 和 Runtime.callFunctionOn 把真实节点交给当前文档的隔离环境。目标高亮 450 毫秒后复核。对象组释放时清除临时节点。
- [定位器](../internal/element/locator.js) 用同一引擎完成拾取反查、测试和回放。等待保留直接命中的对象。身份信息使用标签、类型、角色、关联文字、名称、稳定标识等。标签文字只作证据，不声称是完整的无障碍名称。查询必须位于原来的来源、路径、表单或业务行。列表缺少业务键时，可使用同行唯一的静态文字。同名目标优先按稳定 ID、所属区域和标题区分。仍然重复时记录作用域内的 DOM 顺序与数量，包含隐藏项。只有用户选择按顺序定位并测试通过后才能执行。数量改变时停止，数量相同但顺序变化时可能选错。低可靠目标提示测试定位。URL 不保存查询串或片段，不能区分仅通过这些字段切换且身份完全相同的页面。
- [执行器](../engine.go) 调用 [时间与页面等待](../internal/steps/wait.go) 或 [元素等待](../internal/element/wait.go)。流程停止通过上下文取消。时间等待的暂停即时保留剩余时长，其余等待遵循原有节点间暂停规则。元素等待每 150 毫秒检查一次，按节点设置限时，默认 15 秒，不滚动、不聚焦、不写入。隐藏仍算存在，允许明确记录初始未出现。

定位评分参考 [Playwright selectorGenerator.ts](https://github.com/microsoft/playwright/blob/caf60ae7e953a04aca123fe2a356d2b2d7a81c00/packages/injected/src/selectorGenerator.ts)（Copyright Microsoft Corporation，[Apache-2.0](../internal/element/upstream/PUPPETEER-LICENSE)），按测试属性、无障碍信息、文字与结构等证据排序，降低位置索引的优先级。使用 [Finder](https://github.com/antonmedv/finder) 4.0.2 补充 CSS，MIT 许可随生成脚本分发。不依赖 Playwright 运行时。

## 拾取目标判定

先把 CSS 伪元素还原为所属元素，再按操作沿实际渲染层级查找目标，包括开放式组件和插槽。点击优先选择最近的交互控件，输入识别关联的表单控件，滚动按方向选择可滚动容器，拖拽识别可拖动源，等待保留观察对象。回放时从目标中心重新检查实际命中路径，遇到遮挡、其他控件或禁用状态时拒绝触发。网站名称、具体文案和固定坐标不参与判定。

## 通用元素服务

Go 层通过 Pick 按意图修正目标，Probe 只读返回匹配数、冲突字段、可见性和就绪状态。Execute、Drag 仅供内部调用，未导出为 Wails 绑定。

| 意图 | 行为 |
| --- | --- |
| click、doubleClick、rightClick | 识别图标或文字所属的交互控件，鼠标移入后重新检查，再发送 CDP 按下和释放 |
| input、clear | 解析关联标签，聚焦并复核真实焦点。输入在光标处插入，清空全选后退格 |
| move、hover | 保留所指元素，向验证过的命中点移动 |
| scrollUp、scrollDown、scrollLeft、scrollRight | 选最近可滚动容器。距离为正数，单位为 CSS 像素，默认 120 |
| pageScrollUp、pageScrollDown、pageScrollLeft、pageScrollRight | 明确使用当前文档滚动容器 |
| dragStart、dragEnd | 分别拾取。按下后定位终点，移动后再次验证，失败时取消拖动并释放鼠标 |
| appear、gone | 只观察存在性，不自动提升到交互控件 |

[动作准备](../internal/element/prepare.go) 与[执行](../internal/element/actions.go) 共用[全局默认超时](../internal/timeout/timeout.go)，流程节点默认 15 秒。必要时滚动，确认节点有布局区域，按所属视口裁剪并逐层换算坐标。两次采样间隔 40 毫秒，容差 1 CSS 像素。验证目标身份、遮挡和独立子控件，禁止脚本强制点击。鼠标移动途中复用本次操作的节点，复核所属页面、作用域、身份、位置和遮挡，抵达目标后完整重查定位规则与唯一性。确认前的短暂重建可重查，发出后失联不重发。调用方取消当前上下文后，恢复时须重新准备目标。通用动作不新增流程类型。

## 上游与可重复构建

[DevTools Frontend 固定提交](https://github.com/ChromeDevTools/devtools-frontend/tree/ce43d32f95704058b19f2a15bc27464838851d38/front_end/panels/recorder/injected) 为 `ce43d32f95704058b19f2a15bc27464838851d38`。此提交为独立选定的源码版本，未证明与 Chrome 159 内置面板完全同版。

上游 injected.ts → RecordingClient → SelectorComputer.getSelectors → 各类选择器生成方法。核对 injected/BUILD.gn、selectors/CSSSelector.test.ts 和面板 injected.test.ts。[适配器](../internal/element/recorder.js) 直接调用上游 CSS、XPath、ARIA、Text、Pierce 生成器。默认七个属性按原顺序。额外尝试同一 CSS 算法的 name、aria-label 配置和非优化 XPath，按实际反查去重。候选种类由 kind 表示，XPath 保留原表达式，不再加面板的 xpath/ 前缀。

| 类型 | 生成与回放 |
| --- | --- |
| CSS | 上游生成。按开放式影子根逐段 querySelectorAll，和原作用域求交后验证 |
| XPath | 上游生成。单段 document.evaluate 快照，校验作用域和身份 |
| ARIA | 用 Chrome 命令行 API 提供的 getAccessibleName、getAccessibleRole 在隔离环境中按名称和角色逐段精确匹配。单段规则优先核对作用域内唯一的身份候选。直接核对失败时仍执行完整查询，区分未命中与冲突 |
| Text | 上游最短文本及 textQuerySelectorAll。跳过输入类控件和敏感文字 |
| Pierce | 上游 computePierceSelector 和 queryPierceSelectorAll，保留路径分段 |
| iframe、开放式 Shadow DOM | 按顺序保存宿主链。同类宿主缺乏独立标识时，尝试使用唯一父容器和宿主标签组合。容器重复或丢失时停止匹配 |
| 封闭式 Shadow DOM、Canvas | 不定位内部对象。未知规则拒绝执行 |

[框架路由](../internal/element/frames.go) 按页面上的框架宿主匹配 Chrome 返回的 FrameID。同进程框架使用各自的隔离上下文，跨进程框架按目标 ID 自动附加独立会话。拾取中框架树变化会取消本次请求，重新拾取时再附加。刷新后重新解析宿主链。拾取和视口内测试逐层检查框架遮挡。执行等待只检查 DOM 存在性，框架丢失不视为元素消失。

拾取和测试定位在选定标签页后隐藏客户端。在拾取浏览器内按下鼠标右键即可取消本次操作。结束、取消、超时或断开时恢复客户端。拾取前记录窗口位置、大小、最大化状态和置顶状态，退出时恢复。测试定位直接高亮视口内的目标，不采集截图。精确规则全部未命中时，仅在原范围内按稳定标识、名称及标签给出至多三条建议，排除冲突并标出在所属视口的大致位置。建议不参与执行。

[上游目录](../internal/element/upstream) 收录同一固定提交的 Recorder 选择器及其依赖，Text 和 Pierce 仅调整模块引用路径。Chromium 源码遵循 BSD-3-Clause，Puppeteer 的 PierceQuerySelector、TextContent 和 TextQuerySelector 遵循 Apache-2.0。构建使用 package-lock.json 中的 Rolldown，将两份许可全文附在生成脚本中。运行无需打开 DevTools 或下载选择器。升级时核对源码、依赖、文件头、默认属性和候选形状，更新 revision 及校验值，再验证新旧目标。

[Windows Actions](https://github.com/Marcus1337X/ChromiumAlpha/actions/runs/52928439794) 使用 Windows Server 2022、Node 24、Go 1.27.5、Wails 2.17.8、chromedp 0.25.0、cdproto 0.162.7、Chrome for Testing 159.0.8154.112，实测 CDP 1.3。先运行 npm ci 与 npm run build，prebuild 打包 recorder.gen.js 和 queries.gen.js，Go embed 把生成器和独立查询脚本嵌入应用。设置 CHROME_TEST_EXE 后运行以下检查。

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
| T01 | SVG 圆形和文字分别拾取到所属按钮，拾取时零点击，执行后只提交一次 |
| T02 | 拾取链接、表单按钮无业务事件。退出检查后测试页点击只提交一次 |
| T03 | 真实 Chrome 验证 Esc、取消与刷新。Vue 组件模拟切换节点和迟到回包，原节点和新节点均不被覆盖。断开连接另测 |
| T04 | 从 label 定位输入框，测试定位不改变焦点或内容，执行输入后只修改关联输入框 |
| T05 | 真实拾取后 JSON 往返，修改 ID 和 class 后由备用规则找回。另测 App.Save、Load 和刷新后执行 |
| T06 | 重排行后点击 A102 一次，A101 零次。移除 A102 后报告范围丢失 |
| T07 | 重复按钮需显式确认序号，数量改变时拒绝执行 |
| T08 | 主标识复用时报告身份冲突 |
| T09 | 等待暂时禁用及动画结束，只提交一次。持续遮挡时超时，点击总数不增加 |
| T10 | 125% 缩放的嵌套滚动容器内找回视口外按钮并点击。持续遮挡另测 |
| T11 | 只读控件拒绝写入。聚焦时被替换的控件不向新输入框写入 |
| T12 | 隐藏仍存在，移除才成功。初始缺失有记录，断线不报消失 |
| T13 | 真实点击同源和跨进程 iframe 内部按钮，框架内外分别嵌套开放式影子根。验证刷新、遮挡、宿主移除、缩放的 srcdoc 框架和封闭式根拒绝 |
| T14 | 测试页真实点击一次，在调度函数返回前主动关闭连接并模拟回执丢失，报告结果未知且未补发。未模拟物理网络中断 |
| T15 | 50 次取消后逐次确认对象组哨兵失效，页面监听器数无增长，退出后单击只提交一次 |
| T16 | 检查密码框测试值、输入内容、Cookie 样本和临时句柄未写入目标 JSON 或调试日志。可见业务文字仍可能包含隐私 |
| T17 | 20 轮清空、输入和点击，逐轮核对内容与提交次数，共 20 次提交。另测 20 次重载后延迟插入，交替使用 CSS 和 XPath 等待 |
| T18 | 中文、引号、方括号、反斜杠的测试属性经真实拾取和 JSON 往返验证 |
| R01 | 云端清洁构建。测试页载入后令该标签页离线，执行旧目标回放、新拾取和等待。未断开整台机器网络冷启动 |
| R02 | 真实上游双路径验证。移除生成器时拒绝新拾取，可复用已有目标 |
| R03 | 使用 Chrome 安装包内原生录制客户端自动对照六个控件，见下文。未手动操作 DevTools 面板 |
| R04 | CSS、XPath、ARIA、Text、Pierce 各自单独重载回放，拒绝错误段数和未知类型 |
| R05 | 去掉测试属性后通过备用路径找回，行丢失另有覆盖 |
| R06 | 按 3570916 的 v2 格式加载旧目标，在新拾取前独立回放。未知版本拒绝。未执行整机跨版本安装升级 |
| R07 | 刷新取消、断线和页面全局隔离已验证。未覆盖快速切换标签页的所有时序 |
| R08 | 五类规则均独立反查。移除特权绑定后不生成 ARIA，已有 ARIA 规则报告不可用 |

[滚动与拖拽](../internal/element/actions_test.go) 已验证内层容器滚动 120 CSS 像素，HTML5 拖动源和放置区域分别触发一次 dragstart 和 drop。[指针测试](../internal/element/dispatch_test.go) 另测悬停、双击和右键。未逐一覆盖所有方向、跨窗口拖动或第三方拖拽框架。

### 原生录制对照

[CI 专用读取脚本](../internal/element/native-recorder.mjs) 从固定版本 Chrome 的 resources.pak 读取 DevTools Recorder 资源 53069，校验 SHA-256 为 9dbbc053d8b6fd141946e99b102d8aa860a2dcde507c14b38b7ae382720ea115。脚本只在测试进程中使用，不随应用分发。升级 Chrome 后须重新核对该资源。

[录制对照](../internal/element/comparison_test.go) 在隔离环境启动原生 RecordingClient，使用默认测试属性和五类选择器，依次点击测试属性按钮、普通按钮、关联标签、输入框和两个业务行的同名按钮。读取真实录制事件，仅剥离类型前缀并保留路径段。输入控件出于隐私考虑跳过 ARIA 和 Text。业务行另由作用域验证。

| 控件 | Chrome 原生候选 | 与适配器一致 |
| --- | --- | --- |
| 带测试属性的搜索按钮 | ARIA、CSS、XPath、Pierce | 4/4 |
| 普通按钮 | ARIA、CSS、XPath、Pierce、Text | 5/5 |
| 关联标签 | CSS、XPath、Pierce、Text | 4/4 |
| 输入框 | ARIA、CSS、XPath、Pierce | 3/4，主动排除 ARIA |
| A101 与 A102 的同名按钮 | 各有 CSS、XPath、Pierce | 各 3/3 |

### 候选找回评估

[标注样本](../internal/element/suggestions_test.go) 中，七个候选的首位符合预期，前三位均无硬冲突，第一和第二名的证据数为 3 和 2。仅剩单个标签匹配的样本排在首位。两例均未自动执行。样本只说明受控页面排序结果，无法据此估计真实网页命中率。

### 手工对照方法

在独立测试机以 HTTP 提供 testdata.html。使用同版本有头 Chrome，在 DevTools Recorder 中保留默认属性、启用全部选择器，依次记录测试属性按钮、普通链接、关联标签、两个同名行按钮。导出后对照类型、路径段、元素身份及行键。比较时区分本项目跳过的类型和额外备用规则。此步骤需要操作 DevTools 窗口，按项目规则未占用本地桌面执行。
