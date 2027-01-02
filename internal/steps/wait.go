package steps

import (
	"context"
	"errors"
	"math/rand/v2"
	"regexp"
	"strings"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/chromedp"
)

var secondsFormat = regexp.MustCompile("^[0-9]+([.][0-9]{1,3})?$")

func parseSeconds(value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if !secondsFormat.MatchString(value) {
		return 0, errors.New("请输入非负秒数，最多 3 位小数")
	}
	d, err := time.ParseDuration(value + "s")
	if err != nil {
		return 0, errors.New("等待时间过长")
	}
	return d, nil
}

func (n Node) TimeLimit() (time.Duration, error) {
	if strings.TrimSpace(n.Timeout) == "" {
		return timeout.NodeDefault, nil
	}
	d, err := parseSeconds(n.Timeout)
	if err != nil || d <= 0 {
		return 0, errors.New("请输入大于 0 的秒数，最多 3 位小数")
	}
	return d, nil
}

func (n Node) bounds() (time.Duration, time.Duration, error) {
	if n.Mode == "fixed" {
		d, err := parseSeconds(n.Seconds)
		return d, d, err
	}
	if n.Mode != "range" {
		return 0, 0, errors.New("请选择等待方式")
	}
	min, err := parseSeconds(n.Minimum)
	if err != nil {
		return 0, 0, err
	}
	max, err := parseSeconds(n.Maximum)
	if err != nil {
		return 0, 0, err
	}
	if max < min {
		return 0, 0, errors.New("最高时间不能低于最低时间")
	}
	return min, max, nil
}

func (n Node) Duration() (time.Duration, error) {
	min, max, err := n.bounds()
	if err != nil || min == max {
		return min, err
	}
	return min + time.Duration(rand.Int64N((max-min).Milliseconds()+1))*time.Millisecond, nil
}

func WaitLoaded(flow, tab context.Context) error {
	if tab == nil {
		return errors.New("请先启动环境")
	}
	ctx, cancel := context.WithTimeout(tab, timeout.Limit(tab))
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()
	for {
		ready, err := chromedp.Run(ctx, chromedp.Evaluate[bool]("document.readyState === 'complete'"))
		if err != nil {
			return err
		}
		if ready {
			return nil
		}
		select {
		case <-ctx.Done():
			if flow.Err() != nil {
				return flow.Err()
			}
			if tab.Err() != nil {
				return errors.New("浏览器连接已断开")
			}
			return errors.New("等待页面加载超时")
		case <-time.After(100 * time.Millisecond):
		}
	}
}
