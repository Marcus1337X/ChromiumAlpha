package element

import "testing"

func TestReadLiveText(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(document.body.innerHTML='<p data-testid="price">旧价格</p><textarea name="note">old</textarea>',true)`)
	price := pick(t, ctx, "p", "read")
	note := pick(t, ctx, "textarea", "read")
	check(t, ctx, `(document.querySelector('p').textContent='新价格',document.querySelector('textarea').value='  新值\n',true)`)
	for spec, want := range map[*Spec]string{price: "新价格", note: "  新值\n"} {
		if got, err := ReadText(ctx, spec); err != nil || got != want {
			t.Fatalf("read %q, want %q: %v", got, want, err)
		}
	}
}

func TestInspectStateWithoutInput(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(document.body.innerHTML='<input type="checkbox" id="agree" checked>',true)`)
	spec := pick(t, ctx, "#agree", "read")
	check(t, ctx, `(document.querySelector('input').disabled=true,true)`)
	r, err := Inspect(ctx, spec, false)
	if err != nil || r.Checked == nil || !*r.Checked || r.Readiness == "OK" || !r.Visible {
		t.Fatalf("disabled checkbox: %+v %v", r, err)
	}
	check(t, ctx, `document.querySelector('input').checked && document.activeElement!==document.querySelector('input')`)
	check(t, ctx, `(document.body.innerHTML='',true)`)
	if r, err = Inspect(ctx, spec, false); err != nil || r.Code != "NOT_FOUND" {
		t.Fatalf("removed checkbox: %+v %v", r, err)
	}
}

func TestPickerOrderListRerender(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
	  window.opened=[]
	  window.renderOrders=names=>{
	    document.body.innerHTML='<ul>'+names.map(name=>'<li><span>'+name+'</span> <button><svg width="24" height="24"><circle cx="12" cy="12" r="10"/></svg>查看订单</button></li>').join('')+'</ul>'
	  }
	  document.addEventListener('click',e=>opened.push(e.target.closest('li')?.firstChild.textContent))
	  renderOrders(['订单甲','订单乙','订单丙'])
	  return true
	})()`)
	spec := pick(t, ctx, "li:nth-child(2) circle", "click")
	if len(spec.Scope) != 1 || spec.Scope[0].Value != "订单乙" || spec.Identity.Tag != "button" {
		t.Fatal("missing order context", spec.Scope)
	}
	for _, order := range []string{`['订单乙','订单甲','订单丙']`, `['订单丁','订单丙','订单乙']`, `['订单甲','订单乙']`} {
		check(t, ctx, "(renderOrders("+order+"),true)")
		if err := Execute(ctx, spec, ""); err != nil {
			t.Fatal(order, err)
		}
	}
	check(t, ctx, `opened.join(',')==='订单乙,订单乙,订单乙'`)
	for _, order := range []string{`['订单乙','订单乙']`, `['订单甲','订单丁']`} {
		check(t, ctx, "(renderOrders("+order+"),true)")
		if r, err := Probe(ctx, spec, "click"); err == nil || r.Code != "SCOPE_MISSING" {
			t.Fatal(r, err)
		}
	}
	check(t, ctx, "opened.length===3")
	t.Log("three complete rerenders targeted order B exactly once each, duplicate and deleted rows blocked at lookup")
}

func TestPickerToolbarIcon(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
	  document.body.innerHTML='<section><button class="archive"><svg width="20" height="20"><circle cx="10" cy="10" r="9"/></svg></button><button class="print"></button></section>'
	  window.actions=[]
	  document.addEventListener('click',e=>actions.push(e.target.closest('button').className))
	  return true
	})()`)
	spec := pick(t, ctx, "circle", "click")
	if spec.Confidence != "weak" {
		t.Fatal("missing low-confidence warning", spec.Confidence)
	}
	check(t, ctx, `(document.querySelector('section').prepend(document.querySelector('.print')),true)`)
	if err := Execute(ctx, spec, ""); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, `actions.join(',')==='archive'`)
	check(t, ctx, `(document.querySelector('.archive').className='delete',true)`)
	if Execute(ctx, spec, "") == nil {
		t.Fatal("changed icon was activated")
	}
	check(t, ctx, "actions.length===1")
}

func TestPickerRepeatedWebComponents(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
	  document.body.innerHTML='<section data-row-id="A"><order-actions></order-actions></section><section data-row-id="B"><order-actions></order-actions></section>'
	  window.orders=[]
	  for (const host of document.querySelectorAll('order-actions')) {
	    host.style.cssText='display:block;width:160px;height:60px'
	    host.attachShadow({mode:'open'}).innerHTML='<button style="width:100%;height:100%">查看详情</button>'
	    host.addEventListener('click',()=>orders.push(host.parentElement.dataset.rowId))
	  }
	  return true
	})()`)
	spec := pick(t, ctx, "section:last-child order-actions", "click")
	if len(spec.ContextPath) != 1 || spec.ContextPath[0].Container == nil || spec.ContextPath[0].Container.Value != "B" {
		t.Fatal("missing component owner", spec.ContextPath)
	}
	check(t, ctx, `(document.body.prepend(document.body.lastElementChild),orders.length===0)`)
	if err := Execute(ctx, spec, ""); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, `orders.join(',')==='B'`)
	check(t, ctx, `(document.body.lastElementChild.dataset.rowId='B',true)`)
	if r, err := Probe(ctx, spec, "click"); err == nil || r.Code != "SCOPE_MISSING" {
		t.Fatal(r, err)
	}
	check(t, ctx, "orders.length===1")
}

func TestPickerDecoratedControls(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
	  document.body.innerHTML='<style>'+
	    'a,button {position:relative;display:inline-block;width:240px;height:52px}'+
	    'a::before,button::after {content:"";position:absolute;inset:0;z-index:1;border-radius:32px;background:rgba(0,0,0,.04)}'+
	    '</style><a href="#login"><span>Sign in</span></a>'+
	    '<div role="dialog"><button><span>Don&#39;t use Chrome</span></button></div>'
	  window.activated=[]
	  document.addEventListener('click',e=>activated.push(e.target.closest('button,a').textContent))
	  return true
	})()`)
	for _, sel := range []string{"a", "button"} {
		spec := pick(t, ctx, sel, "click")
		if spec.Identity.Tag != sel {
			t.Fatal("decoration did not resolve to control", spec.Identity.Tag)
		}
		check(t, ctx, "activated.length===0 && !location.hash")
		if r, err := Probe(ctx, spec, "click"); err != nil || r.Readiness != "OK" {
			t.Fatal(r, err)
		}
	}
}

func TestPickerComposedControls(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
	  document.body.innerHTML='<action-bar><span>Pay</span></action-bar><button data-qa="first">Apply</button><button data-qa="second">Apply</button>'
	  const bar=document.querySelector('action-bar')
	  bar.attachShadow({mode:'open'}).innerHTML='<button aria-label="Pay"><slot></slot></button>'
	  window.clicks=[]
	  bar.shadowRoot.querySelector('button').onclick=()=>clicks.push('pay')
	  for(const b of document.querySelectorAll('button')) b.onclick=()=>clicks.push(b.dataset.qa)
	  return true
	})()`)
	pay := pick(t, ctx, "action-bar span", "click")
	if pay.Identity.Tag != "button" || len(pay.ContextPath) != 1 {
		t.Fatal("slot did not resolve to inner button")
	}
	if err := Execute(ctx, pay, ""); err != nil {
		t.Fatal(err)
	}
	apply := pick(t, ctx, "button[data-qa=second]", "click")
	check(t, ctx, `(document.body.prepend(document.querySelector('button[data-qa=second]')),true)`)
	if err := Execute(ctx, apply, ""); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, `clicks.join(',')==='pay,second'`)
}

func TestPickerRepeatedSidebarActions(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
	  document.body.innerHTML='<aside aria-label="Sidebar"><header><button>Log in</button></header><section><button>Log in</button></section></aside><main><button>Log in</button></main>'
	  window.hits=[]
	  document.addEventListener('click',e=>hits.push(e.target.parentElement.localName))
	  return true
	})()`)
	spec := pick(t, ctx, "aside section button", "click")
	if spec.Confidence == "pending" {
		t.Fatal("nested region was ignored")
	}
	check(t, ctx, `(document.querySelector('aside').prepend(document.querySelector('section')),true)`)
	if err := Execute(ctx, spec, ""); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, `hits.join(',')==='section'`)
	check(t, ctx, `(document.querySelector('section').remove(),true)`)
	if r, err := Probe(ctx, spec, "click"); err == nil || r.Code != "SCOPE_MISSING" {
		t.Fatal(r.Code, err)
	}
}

func TestConfirmedDuplicateTargets(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
	  document.body.innerHTML='<aside aria-label="Sidebar"><button>Log in</button><button>Log in</button></aside>'
	  window.selected=[]
	  document.querySelectorAll('button').forEach((button,i)=>button.onclick=()=>selected.push(i))
	  return true
	})()`)
	spec := pick(t, ctx, "button:last-child", "click")
	if spec.Position == nil || spec.Position.Index != 2 || spec.Confidence != "pending" {
		t.Fatal("expected explicit second position")
	}
	spec.Confidence = "weak"
	if err := Execute(ctx, spec, ""); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, `selected.join(',')==='1'`)
	check(t, ctx, `(document.querySelector('aside').insertAdjacentHTML('afterbegin','<button>Log in</button>'),true)`)
	if Execute(ctx, spec, "") == nil {
		t.Fatal("accepted changed count")
	}
	check(t, ctx, `selected.join(',')==='1' && counts.click===1`)
}
