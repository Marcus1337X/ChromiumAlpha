package element

import "testing"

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
