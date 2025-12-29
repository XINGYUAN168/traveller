package probe

import (
	"fmt"
	"log"
	"math"
	"net"
	"sync"
	"time"

	"my_project/pkg/model"
)

// udpProbeFailure 封装失败返回逻辑
func udpProbeFailure(task *model.UDPProbeTaskDTO, reason string) *model.UDPProbeResultDTO {
	log.Printf("[UDP] Probe failed: ip=%s, port=%d, reason=%s", task.IP, task.Port, reason)
	return &model.UDPProbeResultDTO{
		TaskID:     task.TaskID,
		IP:         task.IP,
		Port:       task.Port,
		PacketLoss: 100.0,
		MinRTT:     0,
		MaxRTT:     0,
		AvgRTT:     0,
		Success:    false,
	}
}

// ExecuteUDPProbeTask 高性能并发版 UDP 探测
// 面试亮点：使用 Goroutine + Channel 实现并发探测，将总耗时从 (Count * Timeout) 降低到 (Timeout)
func ExecuteUDPProbeTask(task *model.UDPProbeTaskDTO) *model.UDPProbeResultDTO {
	// 1. 基础参数校验
	if net.ParseIP(task.IP) == nil {
		return udpProbeFailure(task, "invalid IP address")
	}
	if task.Port <= 0 || task.Port > 65535 {
		return udpProbeFailure(task, "invalid Port")
	}

	address := fmt.Sprintf("%s:%d", task.IP, task.Port)
	timeoutDuration := time.Duration(task.Timeout) * time.Second

	// 2. 初始化并发控制工具
	var wg sync.WaitGroup
	// 创建一个带缓冲的通道，存放每次探测的 RTT 结果
	// 缓冲大小等于探测次数，防止协程阻塞
	resultsChan := make(chan time.Duration, task.Count)

	log.Printf("[UDP] Starting concurrent probe to %s (Count: %d)", address, task.Count)

	// 3. 并发启动探测任务 (Fan-out)
	for i := 0; i < task.Count; i++ {
		wg.Add(1) // 登记一个协程
		go func(seq int) {
			defer wg.Done() // 协程结束时销号

			// 执行单次探测
			rtt, err := sendUDPPacket(address, timeoutDuration)
			if err != nil {
				// 失败时不向通道发送数据，或者发送特定标识（这里选择不发送，直接由最终收到的数量计算丢包）
				// 也可以打个Debug日志，但不要刷屏
				return
			}
			// 成功则将 RTT 发送回主线程
			resultsChan <- rtt
		}(i)
	}

	// 4. 等待所有协程结束 (Wait)
	wg.Wait()
	close(resultsChan) // 关闭通道，告诉接收方：没数据了，别等了

	// 5. 统计结果 (Fan-in)
	var (
		successCount int
		totalRTT     time.Duration
		minRTT       = time.Duration(math.MaxInt64)
		maxRTT       = time.Duration(0)
	)

	// 遍历通道里的所有结果
	for rtt := range resultsChan {
		successCount++
		totalRTT += rtt

		if rtt < minRTT {
			minRTT = rtt
		}
		if rtt > maxRTT {
			maxRTT = rtt
		}
	}

	// 6. 计算最终指标
	loss := calculatePacketLoss(task.Count, successCount)
	var avgRTT time.Duration

	if successCount > 0 {
		avgRTT = totalRTT / time.Duration(successCount)
	} else {
		minRTT = 0 // 修正全失败时的极值
	}

	result := &model.UDPProbeResultDTO{
		TaskID:     task.TaskID,
		IP:         task.IP,
		Port:       task.Port,
		PacketLoss: loss,
		MinRTT:     minRTT,
		MaxRTT:     maxRTT,
		AvgRTT:     avgRTT,
		Success:    loss <= float64(task.Threshold),
	}

	log.Printf("[UDP] Finished. Target: %s, Loss: %.2f%%, AvgRTT: %v", address, loss, avgRTT)
	return result
}

// sendUDPPacket 发送逻辑保持不变，它只负责傻傻地发一个包
func sendUDPPacket(address string, timeout time.Duration) (time.Duration, error) {
	conn, err := net.DialTimeout("udp", address, timeout)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return 0, err
	}

	// 可以在 payload 里带上时间戳或序列号，做更高级的校验，目前用简单字符串即可
	payload := []byte("Traveller_UDP_Probe")
	start := time.Now()

	if _, err := conn.Write(payload); err != nil {
		return 0, err
	}

	buffer := make([]byte, 1024)
	if _, err := conn.Read(buffer); err != nil {
		return 0, err
	}

	return time.Since(start), nil
}

func calculatePacketLoss(total int, success int) float64 {
	if total == 0 {
		return 0.0
	}
	return (float64(total-success) / float64(total)) * 100
}
