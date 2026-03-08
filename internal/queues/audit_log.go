package queues

import (
	"context"
	"encoding/json"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/library/queue"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/service"
)

func init() {
	queue.RegisterConsumer(AuditLog)
}

// AuditLog 审计日志
var AuditLog = &qAuditLog{}

type qAuditLog struct{}

// GetTopic 主题
func (q *qAuditLog) GetTopic() string {
	return consts.QueueAuditLogTopic
}

// Handle 处理消息
func (q *qAuditLog) Handle(ctx context.Context, mqMsg queue.MqMsg) (err error) {
	var data entity.SysAuditLog
	if err = json.Unmarshal(mqMsg.Body, &data); err != nil {
		return err
	}
	return service.SysAuditLog().RealWrite(ctx, &data)
}

