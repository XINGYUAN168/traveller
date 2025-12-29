package model

import "time"

// UDPProbeTaskDTO UDP探测任务数据模型
// 对应 Server 下发的任务结构
type UDPProbeTaskDTO struct {
	TaskID    string    `json:"task_id"`
	IP        string    `json:"ip"`         // 探测目标的IP地址
	Port      int       `json:"port"`       // 探测目标的端口（UDP必须指定端口）
	Count     int       `json:"count"`      // 探测的次数（例如发5个包取平均值）
	Timeout   int       `json:"timeout"`    // 单次探测的超时时间（秒）
	Threshold int       `json:"threshold"`  // 丢包率阈值（超过此值报警）
	CreatedAt time.Time `json:"created_at"` // 任务创建时间
	UpdatedAt time.Time `json:"updated_at"` // 任务更新时间
}

// UDPProbeResultDTO UDP探测结果数据模型
// 对应 Client 上报给 Server 的结果结构
type UDPProbeResultDTO struct {
	TaskID     string        `json:"task_id"`
	IP         string        `json:"ip"`
	Port       int           `json:"port"`        // 结果中包含端口，便于区分
	PacketLoss float64       `json:"packet_loss"` // 丢包率（0.0 - 100.0）
	MinRTT     time.Duration `json:"min_rtt"`     // 最小往返时间
	MaxRTT     time.Duration `json:"max_rtt"`     // 最大往返时间
	AvgRTT     time.Duration `json:"avg_rtt"`     // 平均往返时间
	Success    bool          `json:"success"`     // 探测是否成功（只有全部丢包才算失败，或者根据业务逻辑定义）
}
