package steps

import "fmt"

type Node struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

const (
	Launch = "启动环境"
	Pause  = "暂停环境"
	Stop   = "停止环境"
	Reset  = "重置环境"
)

func Validate(nodes []Node) error {
	for _, node := range nodes {
		switch node.Name {
		case Launch, Pause, Stop, Reset:
		default:
			return fmt.Errorf("不支持的操作「%s」，请删除该节点", node.Name)
		}
		if node.Name == Stop {
			break
		}
	}
	return nil
}
