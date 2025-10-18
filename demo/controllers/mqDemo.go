package controllers

import (
	"demo/services/mq"
	"strconv"
	"time"

	"github.com/astaxie/beego"
)

type MqDemoController struct {
	beego.Controller
}

//简单模式和work工作模式 push方法
// @router /mq/push [*]
func (this *MqDemoController) GetMq() {
	go func() {
		count := 0
		for {
			mq.Publish("", "fyouku_demo", "hello"+strconv.Itoa(count))
			count++
			time.Sleep(1 * time.Second)
		}
	}()
	this.Ctx.WriteString("hello")
}

//订阅模式push
// @router /mq/fanout/push [*]
func (this *MqDemoController) GetFanout() {
	go func() {
		count := 0
		for {
			mq.PublishEx("fyouku.demo.fanout", "fanout", "", "fanout"+strconv.Itoa(count))
			count++
			time.Sleep(1 * time.Second)
		}
	}()
	this.Ctx.WriteString("fanout")
}

//路由模式push
// @router /mq/direct/push [*]
func (this *MqDemoController) GetDirect() {
	go func() {
		count := 0
		for {
			if count%2 == 0 {
				mq.PublishEx("fyouku.demo.direct", "direct", "two", "direct"+strconv.Itoa(count))
			} else {
				mq.PublishEx("fyouku.demo.direct", "direct", "one", "direct"+strconv.Itoa(count))
			}
			count++
			time.Sleep(1 * time.Second)
		}
	}()
	this.Ctx.WriteString("direct")
}

//topic主题模式
// @router /mq/topic/push [*]
func (this *MqDemoController) GetTopic() {
	go func() {
		count := 0
		for {
			if count%2 == 0 {
				mq.PublishEx("fyouku.demo.topic", "topic", "fyouku.video", "fyouku.video"+strconv.Itoa(count))
			} else {
				mq.PublishEx("fyouku.demo.topic", "topic", "user.fyouku", "user.fyouku"+strconv.Itoa(count))
			}
			count++
			time.Sleep(1 * time.Second)
		}
	}()
	this.Ctx.WriteString("topic")
}

// @router /mq/topictwo/push [*]
func (this *MqDemoController) GetTopicTwo() {
	go func() {
		count := 0
		for {
			if count%2 == 0 {
				mq.PublishEx("fyouku.demo.topic", "topic", "a.frog.name", "a.frog.name"+strconv.Itoa(count))
			} else {
				mq.PublishEx("fyouku.demo.topic", "topic", "b.frog.uid", "b.frog.uid"+strconv.Itoa(count))
			}
			count++
			time.Sleep(1 * time.Second)
		}
	}()
	this.Ctx.WriteString("topictwo")
}

//死信队列push
// @router /mq/dlx/push [*]
func (this *MqDemoController) GetDlx() {
	go func() {
		count := 0
		for {
			mq.PublishDlx("fyouku.dlx.a", "dlx"+strconv.Itoa(count))
			count++
			time.Sleep(1 * time.Second)
		}
	}()
	this.Ctx.WriteString("dlx")
}

// @router /mq/dlx/two/push [*]
func (this *MqDemoController) GetTwoDlx() {
	go func() {
		count := 0
		for {
			mq.PublishEx("fyouku.dlx.b", "fanout", "", "dlxtwo"+strconv.Itoa(count))
			count++
			time.Sleep(1 * time.Second)
		}
	}()
	this.Ctx.WriteString("dlxTwo")
}
