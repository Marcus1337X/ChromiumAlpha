//go:build windows && production

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/wailsapp/wails/v2"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

// Exercise the real Wails UI thread and Chrome, including the case where
// Windows leaves the picker above the client despite a successful Show.
func TestPickerDesktopReturn(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("desktop test")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		t.Fatal(err)
	}
	defer windows.CoUninitialize()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/duplicates" {
			fmt.Fprint(w, `<!doctype html><style>body{margin:0}button{width:160px;height:80px}</style><aside aria-label="Sidebar"><button>Log in</button><button>Log in</button></aside><script>window.hits=[];document.querySelectorAll('button').forEach((b,i)=>b.onclick=()=>hits.push(i))</script>`)
			return
		}
		fmt.Fprint(w, `<!doctype html><title>Picker</title><button data-testid="pick" style="padding:64px">Pick me</button>`)
	}))
	defer site.Close()
	a := &App{dir: t.TempDir(), exe: os.Getenv("CHROME_TEST_EXE")}
	if err := a.Save(fmt.Sprintf(`[{"id":"ui","name":"验证","nodes":[{"id":1,"name":"启动环境","icon":"power"},{"id":2,"name":"打开网页","icon":"globe","url":"%s/duplicates"},{"id":3,"name":"左键单击","description":"鼠标左键单击","icon":"pointer","tone":"green","intent":"click"}]}]`, site.URL)); err != nil {
		t.Fatal(err)
	}
	options := desktopOptions(a, "")
	options.SingleInstanceLock = nil
	ready := make(chan struct{})
	startup := options.OnStartup
	options.OnStartup = func(ctx context.Context) { startup(ctx); close(ready) }
	result := make(chan error, 1)
	options.OnDomReady = func(ctx context.Context) {
		defer wr.Quit(ctx)
		<-ready
		if err := exercisePicker(a, site.URL); err != nil {
			result <- err
			return
		}
		if err := exerciseDuplicateButtons(ctx, a, site.URL+"/duplicates"); err != nil {
			result <- err
			return
		}
		result <- exerciseScriptLibrary(ctx)
	}
	if err := wails.Run(options); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func exerciseScriptLibrary(ctx context.Context) error {
	done := make(chan string, 1)
	defer wr.EventsOnce(ctx, "script-ui-result", func(data ...interface{}) { done <- fmt.Sprint(data[0]) })()
	wr.WindowExecJS(ctx, `(async()=>{
	  const wait=async (fn,label)=>{
	    for(let i=0;i<100;i++){
	      const error=document.querySelector('.script-library [role=alert]')
	      if(error)throw Error(error.textContent)
	      const item=fn();if(item)return item
	      await new Promise(r=>setTimeout(r,60))
	    }
	    throw Error('missing '+label+' '+document.querySelector('.panels aside:not([inert])')?.innerText)
	  }
	  const click=async label=>(await wait(()=>[...document.querySelectorAll('button:enabled')].find(b=>
	    (b.getAttribute('aria-label')||b.textContent.trim())===label && !b.closest('[inert]') && b.getClientRects().length),label)).click()
	  const checkEmpty=async text=>{
	    const p=await wait(()=>document.querySelector('.library-list nav p'),text)
	    const a=p.getBoundingClientRect(),b=p.parentElement.getBoundingClientRect()
	    if(p.textContent!==text||Math.abs(a.left+a.right-b.left-b.right)>2||Math.abs(a.top+a.bottom-b.top-b.bottom)>2)throw Error(text+' not centered')
	    p.closest('dialog').querySelector('header button').click()
	    await wait(()=>!document.querySelector('.library-list'),'close empty list')
	  }
	  await click('变量列表')
	  await checkEmpty('暂无变量')
	  await click('脚本列表')
	  await checkEmpty('暂无脚本')
	  document.querySelector('.node-name[title="打开网页"]').click()
	  await click('插入脚本')
	  await click('新建脚本')
	  const scriptName=await wait(()=>document.querySelector('.script-library input'),'script name')
	  if(scriptName.value!=='新脚本'||document.querySelector('.script-library nav'))throw Error('script creation')
	  const source=await wait(()=>document.querySelector('.script-library .cm-content'),'python editor')
	  const checkActions=()=>{
	    const buttons=document.querySelectorAll('.script-library .actions > button')
	    if(buttons.length!==2||buttons[0].ariaLabel!=='测试'||buttons[1].ariaLabel!=='保存'||!buttons[1].disabled)throw Error('script actions')
	  }
	  checkActions()
	  const data=new DataTransfer()
	  data.setData('text/plain','message="你好，ChromiumAlpha"\nprint(message)')
	  source.dispatchEvent(new ClipboardEvent('paste',{clipboardData:data,bubbles:true,cancelable:true}))
	  await wait(()=>[...document.querySelectorAll('.script-library .cm-lineNumbers .cm-gutterElement')].some(el=>el.textContent==='2'&&el.offsetHeight),'second line number')
	  checkActions()
	  await click('测试')
	  await wait(()=>document.querySelector('.script-library .primary:enabled'),'allow tested code')
	  data.setData('text/plain','\n# edit\n')
	  source.dispatchEvent(new ClipboardEvent('paste',{clipboardData:data,bubbles:true,cancelable:true}))
	  await wait(()=>document.querySelector('.script-library .primary:disabled'),'invalidate changed code')
	  await click('测试')
	  await click('保存')
	  await wait(()=>document.querySelector('input[inputmode=url]')?.value.includes('$[新脚本]'),'insert')
	  await wait(()=>document.querySelector('.highlights .script')?.textContent==='$[新脚本]','script highlight')
	  await click('脚本列表')
	  ;(await wait(()=>document.querySelector('.script-library nav button'),'script row')).click()
	  await wait(()=>document.querySelector('.script-library .cm-content'),'reopen editor')
	  checkActions()
	  await click('测试')
	  await wait(()=>document.querySelector('.script-library pre')?.textContent==='你好，ChromiumAlpha','return')
	  await click('保存')
	  ;(await wait(()=>document.querySelector('.script-library.library-list header button'),'close script list')).click()
	  document.querySelector('.connector button[aria-label="添加节点"]').click()
	  await click('变量操作')
	  await click('追加变量')
	  ;(await wait(()=>document.querySelector('.node-name[title="追加变量"]'),'append node')).click()
	  const createTarget=await wait(()=>document.querySelector('aside:not([inert]) .target-row button'),'create target')
	  const setText=(el,text)=>{el.value=text;el.dispatchEvent(new Event('input',{bubbles:true}))}
	  const fillDraft=async(name,value)=>{
	    const input=await wait(()=>document.querySelector('.variable-library[open] input'),'new variable name')
	    const area=document.querySelector('.variable-library textarea')
	    if(document.querySelector('.variable-library nav'))throw Error('list visible during creation')
	    if(input.value!=='新变量')throw Error('default name')
	    if(name!=='新变量')await wait(()=>input.getAttribute('aria-invalid')==='true','duplicate name')
	    setText(input,name)
	    setText(area,'   ')
	    await wait(()=>area.getAttribute('aria-invalid')==='true','blank value')
	    setText(area,value)
	    await wait(()=>area.getAttribute('aria-invalid')==='false','valid value')
	  }
	  const insertDraft=async(name,value)=>{
	    await fillDraft(name,value)
	    ;(await wait(()=>document.querySelector('.variable-library .primary:enabled'),'insert preset')).click()
	    await wait(()=>!document.querySelector('.variable-library'),'close variable library')
	  }
	  createTarget.click()
	  await insertDraft('新变量','内容')
	  await wait(()=>document.querySelector('.target-row select')?.value==='新变量','selected variable')
	  const part=await wait(()=>document.querySelector('.param-choices input[aria-label="指定部分"]'),'target part')
	  part.click()
	  const match=await wait(()=>[...document.querySelectorAll('.param-field label')].find(el=>el.textContent.includes('指定部分')),'match input')
	  if(match.parentElement.querySelector('.insert'))throw Error('unexpected insert controls')
	  createTarget.click()
	  await insertDraft('来源','样本')
	  await wait(()=>!document.querySelector('.variable-library')&&document.querySelector('.target-row select')?.value==='来源','second variable')
	  const list=document.querySelector('.target-row select')
	  list.value='新变量'
	  list.dispatchEvent(new Event('change',{bubbles:true}))
	  await wait(()=>list.value==='新变量','switch target')
	  const field=list.closest('.parameters').querySelector('.param-field:has(.insert) textarea')
	  const fill=text=>{field.value=text;field.dispatchEvent(new Event('input',{bubbles:true}))}
	  fill('前${新变量}后')
	  await wait(()=>field.getAttribute('aria-invalid')==='true','reject self reference')
	  fill('前后')
	  field.setSelectionRange(1,1)
	  await click('插入变量')
	  const menu=await wait(()=>document.querySelector('.references:popover-open'),'variables')
	  if(menu.querySelector('.items').textContent.trim()!=='来源')throw Error('unexpected variable options')
	  menu.querySelector('.items button').click()
	  await wait(()=>field.value==='前${来源}后','insert variable')
	  fill('前${来源}待替换后')
	  field.setSelectionRange(field.value.indexOf('待替换'),field.value.length-1)
	  await click('插入变量')
	  menu.querySelector('.add').click()
	  await insertDraft('多行','第一行\n第二行')
	  await wait(()=>field.value==='前${来源}${多行}后'&&field.getClientRects().length,'create and insert')
	  await wait(()=>!document.querySelector('.variable-library'),'close library')
	  await click('变量列表')
	  ;(await wait(()=>document.querySelector('.variable-library nav button:last-child span'),'saved variable')).click()
	  await wait(()=>document.querySelector('.variable-library textarea')?.value==='第一行\n第二行','preview variable')
	  const library=document.querySelector('.variable-library')
	  const nameBox=library.querySelector('input').getBoundingClientRect()
	  const trash=library.querySelector('.danger').getBoundingClientRect()
	  if(nameBox.top!==trash.top||nameBox.bottom!==trash.bottom)throw Error('delete button alignment')
	  const editSize=library.getBoundingClientRect()
	  setText(library.querySelector('input'),'已修改')
	  setText(library.querySelector('textarea'),'新内容')
	  await click('保存')
	  await wait(()=>field.value==='前${来源}${已修改}后'&&library.querySelector('nav'),'edit variable')
	  const edited=library.querySelector('nav button:last-child')
	  if(edited.textContent.trim()!=='已修改')throw Error('expected variable name only')
	  edited.click()
	  const content=await wait(()=>library.querySelector('textarea'),'reopen saved variable')
	  if(content.value!=='新内容')throw Error('saved variable content')
	  setText(content,'放弃修改')
	  library.querySelector('header button').click()
	  ;(await wait(()=>library.querySelector('nav button:last-child'),'return to variable list')).click()
	  await wait(()=>library.querySelector('textarea')?.value==='新内容','discard changes')
	  library.querySelector('header button').click()
	  await click('新建预设变量')
	  await fillDraft('临时','测试')
	  const newSize=library.getBoundingClientRect()
	  const saveBox=library.querySelector('.name .primary').getBoundingClientRect()
	  if(saveBox.top!==trash.top||saveBox.bottom!==trash.bottom)throw Error('save button alignment')
	  if(editSize.width!==newSize.width||editSize.height!==newSize.height)throw Error('variable dialog size')
	  await click('保存')
	  ;(await wait(()=>library.querySelector('nav button:last-child'),'reopen variable')).click()
	  await wait(()=>library.querySelector('textarea')?.value==='测试','saved content')
	  await click('删除变量')
	  await wait(()=>library.querySelector('nav')&&!library.querySelector('nav').textContent.includes('临时'),'delete variable directly')
	  document.querySelector('.variable-library header button').click()
	  window.runtime.EventsEmit('script-ui-result','ok')
	})().catch(e=>window.runtime.EventsEmit('script-ui-result',String(e)))`)
	select {
	case value := <-done:
		if value != "ok" {
			return errors.New(value)
		}
		fmt.Println("PASS script UI: test, save and insert")
		return nil
	case <-time.After(12 * time.Second):
		return errors.New("script UI timed out")
	}
}

func exercisePicker(a *App, url string) error {
	originalEmit, originalShow := a.emit, a.showClient
	defer func() { a.emit = originalEmit; a.showClient = originalShow }()
	var page context.Context
	var clickErr error
	phase := "starting"
	a.emit = func(name string, value any) {
		if name != "element-phase" {
			return
		}
		phase = value.(map[string]string)["phase"]
		if phase == "picking" {
			clickErr = chromedp.Do(page, chromedp.MouseEvent(chromedp.MouseMoved, 72, 72), chromedp.MouseClickXY(72, 72))
			if clickErr != nil {
				a.CancelElement("desktop")
			}
		}
	}
	if err := a.SetPickerOpen(true); err != nil {
		return err
	}
	defer a.SetPickerOpen(false)
	page = a.pickBrowser.Active()
	if err := chromedp.Do(page, chromedp.Navigate(url)); err != nil {
		return err
	}
	id := string(chromedp.FromContext(page).Target.TargetID)
	chrome := visibleWindow(uint32(chromedp.FromContext(page).Browser.Process().Pid), "Chrome_WidgetWin_1")
	client := a.clientHandle()
	if chrome == 0 || client == 0 {
		return errors.New("missing desktop window")
	}
	show := a.showClient
	show(true)
	time.Sleep(200 * time.Millisecond)
	before, err := captureClient(client)
	if err != nil {
		return err
	}
	covered := false
	a.showClient = func(on bool) {
		show(on)
		if !on {
			return
		}
		for deadline := time.Now().Add(time.Second); !windows.IsWindowVisible(windows.HWND(client)) && time.Now().Before(deadline); {
			time.Sleep(10 * time.Millisecond)
		}
		// Reproduce the observed ordering without injecting desktop input.
		// Let the Wails UI thread finish its asynchronous foreground request,
		// then put the client directly behind the browser.
		time.Sleep(100 * time.Millisecond)
		if ok, _, e := positionWindow.Call(client, chrome, 0, 0, 0, 0, 1|2|16); ok == 0 {
			clickErr = fmt.Errorf("fixture positioning: %w", e)
		}
		covered = behind(client, chrome)
	}
	_, pickErr := a.ElementTask("desktop", `{"name":"左键单击"}`, false, id)
	if clickErr != nil {
		return clickErr
	}
	time.Sleep(300 * time.Millisecond)
	after, err := captureClient(client)
	if err != nil {
		return err
	}
	if !covered || behind(client, chrome) || before.pinned != after.pinned || before.placement.normal != after.placement.normal || !windows.IsWindowVisible(windows.HWND(client)) {
		return fmt.Errorf("picker=%v covered during show=%v, still covered=%v, before=%+v after=%+v", pickErr, covered, behind(client, chrome), before, after)
	}
	if pickErr != nil {
		return fmt.Errorf("picker phase %s: %w", phase, pickErr)
	}
	return nil
}

// Drive the shipped Vue controls. Only the selection gesture in Chrome is
// supplied by CDP. The test never assigns a confidence level or calls Start.
func exerciseDuplicateButtons(ctx context.Context, a *App, url string) error {
	if err := a.SetPickerOpen(true); err != nil {
		return err
	}
	page := a.pickBrowser.Active()
	if err := chromedp.Do(page, chromedp.Navigate(url)); err != nil {
		return err
	}
	emit := a.emit
	a.emit = func(name string, data any) {
		emit(name, data)
		if name == "element-phase" && data.(map[string]string)["phase"] == "picking" {
			if err := chromedp.Do(page, chromedp.MouseEvent(chromedp.MouseMoved, 240, 40), chromedp.MouseClickXY(240, 40)); err != nil {
				a.CancelElement(data.(map[string]string)["token"])
			}
		}
	}
	uiErr := make(chan error, 1)
	defer wr.EventsOnce(ctx, "duplicate-ui-error", func(data ...interface{}) { uiErr <- fmt.Errorf("duplicate UI error: %v", data) })()
	wr.WindowExecJS(ctx, `(async()=>{
	  const wait=async fn=>{for(let i=0;i<160;i++){
	    const message=document.querySelector('.target .failure')?.textContent
	    if(message)throw Error(message)
	    const v=fn();if(v)return v
	    await new Promise(r=>setTimeout(r,80))
	  }throw Error('control unavailable: '+document.querySelector('.target')?.innerText)}
	  const button=label=>[...document.querySelectorAll('.target button:enabled')].find(b=>(b.getAttribute('aria-label')||b.textContent.trim())===label)
	  window.dispatchEvent(new Event('focus'))
	  ;(await wait(()=>document.querySelector('.node-name[title="左键单击"]'))).click()
	  ;(await wait(()=>button('拾取元素'))).click()
	  ;(await wait(()=>button('测试并确认第 2 个'))).click()
	  await wait(()=>document.querySelector('.target')?.textContent.includes('按顺序定位'))
	  const add=async (lane,category,name,scope='')=>{
	    ;(await wait(()=>document.querySelector(scope+'.connector button[aria-label="'+lane+'添加节点"]'))).click()
	    for(const label of [category,name]){
	      ;(await wait(()=>[...document.querySelectorAll('.picker button')].find(b=>!b.closest('[inert]') && b.textContent.trim()===label))).click()
	    }
	    return wait(()=>document.querySelector('.node-name[title="'+name+'"]'))
	  }
	  const fill=async (label,value)=>{
	    const input=await wait(()=>[...document.querySelectorAll('aside:not([inert]) .param-field label')].find(el=>el.textContent.trim().startsWith(label))?.control)
	    input.value=value
	    input.dispatchEvent(new Event('input',{bubbles:true}))
	  }
	  ;(await add('','循环控制','次数循环')).click()
	  await fill('循环次数','2')
	  ;(await add('循环体','条件判断','网址判断')).click()
	  await fill('比较内容','/unmatched')
	  ;(await wait(()=>document.querySelector('.card[data-level="2"]'))).click()
	  const end=await wait(()=>document.querySelector('input[aria-label="结束流程"]'))
	  if(!end.checked || document.querySelector('.card[data-level="3"]'))throw Error('recovery should be off by default')
	  await fill('比较内容','/miss-again')
	  document.querySelector('input[aria-label="继续自救"]').click()
	  const third=await wait(()=>document.querySelector('.card[data-level="3"]'))
	  const cards=[1,2,3].map(n=>document.querySelector('.card[data-level="'+n+'"]'))
	  if(cards.slice(1).some((card,i)=>card.offsetWidth>=cards[i].offsetWidth||card.offsetHeight>=cards[i].offsetHeight)) throw Error('decision sizes')
	  third.click()
	  await wait(()=>!document.querySelector('input[aria-label="继续自救"]'))
	  await fill('比较内容','/duplicates')
	  if(document.querySelector('.fork .fork .fork .destination')?.textContent.trim()!=='结束流程')throw Error('missing final fallback')
	  if(document.querySelector('.fork .fork .fork button[aria-label="不成立添加节点"]'))throw Error('unbounded recovery')
	  for (const scope of ['.fork ', '.fork .fork ']) {
	    ;(await wait(()=>document.querySelector(scope+'button[aria-label="添加补救步骤"]'))).click()
	    const category=async label=>wait(()=>[...document.querySelectorAll('.picker:not([inert]) .categories button')].find(b=>b.textContent.trim()===label))
	    await category('条件判断')
	    await category('循环控制')
	    ;(await category('等待操作')).click()
	    ;(await wait(()=>[...document.querySelectorAll('.picker:not([inert]) .actions button')].find(b=>b.textContent.trim()==='页面加载'))).click()
	    await wait(()=>!document.querySelector('.picker:not([inert])'))
	  }
	  await add('成立','环境控制','暂停环境','.fork .fork .fork ')
	  const choose=async(label,value)=>{
	    const field=await wait(()=>[...document.querySelectorAll('aside:not([inert]) .param-field label')].find(el=>el.textContent.trim()===label)?.control)
	    field.value=value
	    if(field.value!==value) throw Error('missing option '+value)
	    field.dispatchEvent(new Event('change',{bubbles:true}))
	  }
	  ;(await add('','网页操作','页面前进')).click()
	  await choose('失败处理','异常分支')
	  await add('失败','等待操作','页面加载')
	  ;(await wait(()=>[...document.querySelectorAll('.node-name[title="页面加载"]')][2])).click()
	  await choose('失败处理','异常分支')
	  await choose('成功分支去向','-1')
	  await add('','网页操作','刷新网页')
	  const good=await wait(()=>document.querySelector('.lane-label.success'))
	  const bad=await wait(()=>document.querySelector('.lane-label.failure'))
	  if(!good.querySelector('.outcome path') || !bad.querySelector('.outcome path') ||
	      getComputedStyle(good).backgroundColor===getComputedStyle(bad).backgroundColor ||
	      document.querySelector('.lane-label:not(.success,.failure) .outcome')) throw Error('branch markers')
	  document.querySelector('.node-name[title="页面前进"]').click()
	  const routes=await wait(()=>document.querySelector('aside:not([inert]) .param-pair select'))
	  if([...routes.options].map(o=>o.text).join('/')!=='继续执行/结束流程') throw Error('unexpected branch destinations')
	  ;(await wait(()=>document.querySelector('.controls button[aria-label="运行"]:enabled'))).click()
	})().catch(e=>window.runtime.EventsEmit('duplicate-ui-error',String(e)))`)
	round := 0
	for until := time.Now().Add(32 * time.Second); time.Now().Before(until); time.Sleep(100 * time.Millisecond) {
		select {
		case err := <-uiErr:
			return err
		default:
		}
		s := a.Current()
		if s == nil || s.State == "running" {
			continue
		}
		if s.State == "paused" {
			if len(s.Path) != 4 || s.Path[1].Progress != "不成立" || s.Path[2].Progress != "不成立" || s.Path[3].Progress != "成立" || s.Variables["循环次数"] == nil {
				return fmt.Errorf("unexpected paused path: %v", s.Path)
			}
			if *s.Variables["循环次数"] == fmt.Sprint(round) {
				continue
			}
			round++
			if round > 2 || s.Path[0].Progress != fmt.Sprintf("%d/2", round) {
				return fmt.Errorf("unexpected iteration: %v", s.Path)
			}
			if err := a.Control(s.Flow, "resume"); err != nil {
				return err
			}
			continue
		}
		if s.State != "completed" || round != 2 {
			return fmt.Errorf("duplicate flow: %v", s.Logs)
		}
		logs := strings.Join(s.Logs, "\n")
		if !strings.Contains(logs, "没有下一页") || !strings.Contains(logs, "页面加载 · 成功分支结束流程") || strings.Contains(logs, "执行 刷新网页") {
			return fmt.Errorf("recovery path: %v", s.Logs)
		}
		raw, err := a.Load()
		if err != nil || !strings.Contains(raw, `"next":-1`) || !strings.Contains(raw, `"confidence":"weak"`) || !strings.Contains(raw, `"index":2`) || !strings.Contains(raw, `"name":"网址判断"`) {
			return fmt.Errorf("confirmed selection was not persisted: %v", err)
		}
		for i, tab := range []context.Context{page, a.manager.Active()} {
			hits, err := chromedp.Run(tab, chromedp.Evaluate[string]("JSON.stringify(window.hits)"))
			if err != nil || hits != []string{"[]", "[1]"}[i] {
				return fmt.Errorf("tab %d unexpected clicks %s: %v", i, hits, err)
			}
		}
		fmt.Println("PASS recovery UI: missing forward history, recovered via page load, ended without refresh or browser close")
		fmt.Println("PASS control UI: third check matched after two misses, descending card sizes, paused and resumed in both rounds")
		fmt.Println("PASS duplicate UI: picked second, confirmed and saved, no picker activation, only second clicked once in flow")
		return nil
	}
	raw, _ := a.Load()
	return fmt.Errorf("duplicate UI timed out, saved flow: %s", raw)
}
