package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// =============================
// 数据结构定义
// =============================

// ChunkTask 分片任务 —— 描述一个 HTTP Range 下载请求
type ChunkTask struct {
	Index int   // 分片序号（0-based），用于日志标识
	Start int64 // 字节范围起始（含）
	End   int64 // 字节范围结束（含）
}

// DownloadedChunk 下载结果 —— 一个分片的下载数据
type DownloadedChunk struct {
	Index  int    // 分片序号
	Offset int64  // 写入文件的目标偏移量 (= ChunkTask.Start)
	Data   []byte // 下载到的原始字节
}

// Config 下载器配置
type Config struct {
	URL            string // 下载 URL
	Output         string // 输出文件路径
	ChunkSize      int64  // 每个分片大小，默认 5MB
	MaxDownloaders int    // 下载 worker 上限
	MinDownloaders int    // 下载 worker 下限
	MaxWriters     int    // 写入 worker 上限
	MinWriters     int    // 写入 worker 下限
}

// =============================
// 阶段1：探测文件大小
// =============================
// 发送 HTTP HEAD 请求获取 Content-Length，同时检查是否支持 Range 请求
func getFileSize(ctx context.Context, url string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	if err != nil {
		return 0, fmt.Errorf("创建 HEAD 请求失败: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("HEAD 请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("服务器返回状态码: %d", resp.StatusCode)
	}

	// 检查是否支持 Range 请求
	acceptRanges := resp.Header.Get("Accept-Ranges")
	if acceptRanges != "bytes" {
		return 0, fmt.Errorf("服务器不支持 Range 请求 (Accept-Ranges: %s)", acceptRanges)
	}

	return resp.ContentLength, nil
}

// =============================
// 阶段2：计算分片
// =============================
// 将 [0, fileSize) 按 chunkSize 切分为多个 ChunkTask
func createChunks(fileSize, chunkSize int64) []ChunkTask {
	var chunks []ChunkTask
	for i := int64(0); i < fileSize; i += chunkSize {
		end := i + chunkSize - 1
		if end >= fileSize {
			end = fileSize - 1
		}
		chunks = append(chunks, ChunkTask{
			Index: len(chunks),
			Start: i,
			End:   end,
		})
	}
	return chunks
}

// =============================
// 阶段3：创建本地文件
// =============================
// 创建输出文件并预分配到 fileSize 大小（Truncate）
func createFile(path string, fileSize int64) (*os.File, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("创建文件失败: %w", err)
	}

	// 预分配文件空间，避免写入时磁盘碎片
	if err := f.Truncate(fileSize); err != nil {
		f.Close()
		return nil, fmt.Errorf("预分配文件空间失败: %w", err)
	}

	return f, nil
}

// =============================
// 下载 Worker
// =============================
// 从 chunkCh 取任务 → 获取信号量 → HTTP Range GET → 释放信号量 → 发送到 writeCh
// sem 是信号量 channel，控制实际并发度（获取令牌才能干活，干完归还令牌）
func downloadWorker(ctx context.Context, sem chan struct{},
	url string, chunkCh <-chan ChunkTask,
	writeCh chan<- DownloadedChunk, errCh chan<- error,
	downloadedBytes *int64, wg *sync.WaitGroup) {

	defer wg.Done()

	for task := range chunkCh {
		// 获取信号量令牌（控制并发度）
		select {
		case sem <- struct{}{}: // 获取令牌
		case <-ctx.Done():
			return
		}

		// 执行 HTTP Range GET 下载
		data, err := downloadChunk(ctx, url, task)

		// 释放信号量令牌（无论成功失败都要归还）
		<-sem

		if err != nil {
			sendError(ctx, errCh, fmt.Errorf("下载分片 %d 失败: %w", task.Index, err))
			return
		}

		// 更新已下载字节数（原子操作）
		atomic.AddInt64(downloadedBytes, int64(len(data)))

		// 发送到写入通道
		select {
		case writeCh <- DownloadedChunk{
			Index:  task.Index,
			Offset: task.Start,
			Data:   data,
		}:
		case <-ctx.Done():
			return
		}
	}
}

// downloadChunk 执行单个分片的 HTTP Range GET 下载
func downloadChunk(ctx context.Context, url string, task ChunkTask) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 设置 Range 头：bytes=start-end
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", task.Start, task.End))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 检查状态码：206 Partial Content 表示 Range 请求成功
	if resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("Range 请求返回状态码: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}

	return data, nil
}

// =============================
// 写入 Worker
// =============================
// 从 writeCh 取结果 → 获取信号量 → WriteAt 写入文件指定偏移 → 释放信号量
// WriteAt 底层调用 pwrite，是线程安全的，无需加锁
func writeWorker(ctx context.Context, sem chan struct{},
	file *os.File, writeCh <-chan DownloadedChunk,
	errCh chan<- error, wg *sync.WaitGroup) {

	defer wg.Done()

	for chunk := range writeCh {
		// 获取信号量令牌
		select {
		case sem <- struct{}{}: // 获取令牌
		case <-ctx.Done():
			return
		}

		// 写入文件指定偏移
		n, err := file.WriteAt(chunk.Data, chunk.Offset)

		// 释放信号量令牌
		<-sem

		if err != nil {
			sendError(ctx, errCh, fmt.Errorf("写入分片 %d 失败: %w", chunk.Index, err))
			return
		}

		if n != len(chunk.Data) {
			sendError(ctx, errCh, fmt.Errorf("写入分片 %d 不完整: 期望 %d 字节，实际 %d 字节",
				chunk.Index, len(chunk.Data), n))
			return
		}
	}
}

// =============================
// 错误发送辅助函数
// =============================
// 非阻塞发送错误，避免重复发送导致阻塞
func sendError(ctx context.Context, errCh chan<- error, err error) {
	select {
	case errCh <- err:
	case <-ctx.Done():
	default:
		// errCh 已满（已有错误），忽略
	}
}

// =============================
// 监控/调节协程
// =============================
// 每 2 秒采样 writeCh 队列深度，动态调节信号量
// 信号量用 channel 实现：令牌数 = channel 容量 - channel 当前长度
// worker 工作时向 sem 发送令牌（占位），完成后从 sem 取回令牌（释放）
// monitor 通过调节 sem 的初始令牌数来控制并发度
func monitor(ctx context.Context, writeCh <-chan DownloadedChunk,
	dlSem, wrSem chan struct{}, cfg Config,
	dlCount, wrCount *int64) {

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			depth := len(writeCh)
			capacity := cap(writeCh)
			ratio := float64(depth) / float64(capacity)

			currentDL := atomic.LoadInt64(dlCount)
			currentWR := atomic.LoadInt64(wrCount)

			if ratio > 0.8 {
				// 下载过快：减少下载令牌，增加写入令牌
				if currentDL > int64(cfg.MinDownloaders) {
					select {
					case <-dlSem: // 移除一个下载令牌
						atomic.AddInt64(dlCount, -1)
						fmt.Printf("[调节] 下载过快，减少下载协程: %d → %d\n", currentDL, currentDL-1)
					default:
					}
				}
				if currentWR < int64(cfg.MaxWriters) {
					select {
					case wrSem <- struct{}{}: // 增加一个写入令牌
						atomic.AddInt64(wrCount, 1)
						fmt.Printf("[调节] 写入过慢，增加写入协程: %d → %d\n", currentWR, currentWR+1)
					default:
					}
				}
			} else if ratio < 0.2 {
				// 写入过快（队列空）：增加下载令牌，减少写入令牌
				if currentDL < int64(cfg.MaxDownloaders) {
					select {
					case dlSem <- struct{}{}: // 增加一个下载令牌
						atomic.AddInt64(dlCount, 1)
						fmt.Printf("[调节] 下载过慢，增加下载协程: %d → %d\n", currentDL, currentDL+1)
					default:
					}
				}
				if currentWR > int64(cfg.MinWriters) {
					select {
					case <-wrSem: // 移除一个写入令牌
						atomic.AddInt64(wrCount, -1)
						fmt.Printf("[调节] 写入过快，减少写入协程: %d → %d\n", currentWR, currentWR-1)
					default:
					}
				}
			}
			// ratio 在 20%~80% 之间：均衡，无需调节
		}
	}
}

// =============================
// 日志协程
// =============================
// 每 2 秒打印下载进度：已下载/总量、速度、当前协程数
func logProgress(ctx context.Context, totalSize int64, downloadedBytes *int64,
	dlCount, wrCount *int64, startTime time.Time) {

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	var lastBytes int64
	lastTime := startTime

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			currentBytes := atomic.LoadInt64(downloadedBytes)
			now := time.Now()
			elapsed := now.Sub(lastTime).Seconds()

			// 计算速度（MB/s）
			speed := float64(currentBytes-lastBytes) / elapsed / 1024 / 1024
			progress := float64(currentBytes) / float64(totalSize) * 100

			dl := atomic.LoadInt64(dlCount)
			wr := atomic.LoadInt64(wrCount)

			fmt.Printf("[进度] 已下载: %.2f MB / %.2f MB (%.1f%%) | 速度: %.1f MB/s | 下载协程: %d | 写入协程: %d\n",
				float64(currentBytes)/1024/1024,
				float64(totalSize)/1024/1024,
				progress, speed, dl, wr)

			lastBytes = currentBytes
			lastTime = now
		}
	}
}

// =============================
// 主流程编排
// =============================
func run() error {
	// ---------- 解析命令行参数 ----------
	// Go 的 flag 包遇到第一个非 flag 参数就停止解析
	// 为了支持 partwget http://url -O file 这种格式，手动解析参数
	if len(os.Args) < 4 {
		fmt.Println("用法: partwget <URL> -O <输出文件路径>")
		fmt.Println("示例: partwget http://example.com/file.zip -O file.zip")
		os.Exit(1)
	}

	url := os.Args[1] // 第一个参数是 URL
	output := ""
	// 扫描 -O 参数
	for i := 2; i < len(os.Args)-1; i++ {
		if os.Args[i] == "-O" {
			output = os.Args[i+1]
			break
		}
	}

	if url == "" || output == "" {
		fmt.Println("用法: partwget <URL> -O <输出文件路径>")
		fmt.Println("示例: partwget http://example.com/file.zip -O file.zip")
		os.Exit(1)
	}

	cfg := Config{
		URL:            url,
		Output:         output,
		ChunkSize:      5 * 1024 * 1024, // 5MB
		MaxDownloaders: 8,
		MinDownloaders: 2,
		MaxWriters:     8,
		MinWriters:     2,
	}

	fmt.Println("=== partwget 并发文件下载器 ===")
	fmt.Printf("[探测] URL: %s\n", cfg.URL)

	// ---------- 创建 context ----------
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ---------- 阶段1：探测文件大小 ----------
	fileSize, err := getFileSize(ctx, cfg.URL)
	if err != nil {
		return fmt.Errorf("探测文件大小失败: %w", err)
	}
	fmt.Printf("[探测] 文件大小: %d bytes (%.2f MB), 支持 Range 请求\n",
		fileSize, float64(fileSize)/1024/1024)

	// ---------- 阶段2：计算分片 ----------
	chunks := createChunks(fileSize, cfg.ChunkSize)
	fmt.Printf("[分片] 每片 %dMB, 共 %d 个分片\n", cfg.ChunkSize/1024/1024, len(chunks))

	// ---------- 阶段3：创建本地文件 ----------
	file, err := createFile(cfg.Output, fileSize)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	// 出错时删除不完整的文件（用 completed 标记区分成功/失败）
	completed := false
	defer func() {
		if !completed {
			os.Remove(cfg.Output)
			fmt.Printf("[清理] 已删除不完整的文件: %s\n", cfg.Output)
		}
	}()

	// ---------- 阶段4：启动协程 ----------
	fmt.Printf("[启动] 下载 worker: %d, 写入 worker: %d\n",
		cfg.MinDownloaders, cfg.MinWriters)

	// Channel 定义
	chunkCh := make(chan ChunkTask)                           // 无缓冲：分片任务
	writeCh := make(chan DownloadedChunk, cfg.MaxDownloaders*2) // 有缓冲：下载结果
	errCh := make(chan error, 1)                              // 缓冲 1：错误上报

	// 信号量 channel：控制并发度
	dlSem := make(chan struct{}, cfg.MaxDownloaders)
	wrSem := make(chan struct{}, cfg.MaxWriters)

	// 预填充令牌（令牌在 channel 中表示"可用槽位"）
	// worker 工作时向 sem 发送 struct{}{}（占位），完成后从 sem 取回（释放）
	// 所以初始时 channel 为空，worker 可以自由获取槽位

	// 原子计数器：记录当前协程数和已下载字节数
	var dlCount, wrCount int64
	atomic.StoreInt64(&dlCount, int64(cfg.MinDownloaders))
	atomic.StoreInt64(&wrCount, int64(cfg.MinWriters))
	var downloadedBytes int64

	startTime := time.Now()

	// WaitGroup：分别等待下载和写入 worker 完成
	var downloadWg sync.WaitGroup
	var writeWg sync.WaitGroup

	// 启动下载 worker（数量为 MaxDownloaders，但实际并发度由信号量控制）
	for i := 0; i < cfg.MaxDownloaders; i++ {
		downloadWg.Add(1)
		go downloadWorker(ctx, dlSem, cfg.URL, chunkCh, writeCh, errCh, &downloadedBytes, &downloadWg)
	}

	// 启动写入 worker
	for i := 0; i < cfg.MaxWriters; i++ {
		writeWg.Add(1)
		go writeWorker(ctx, wrSem, file, writeCh, errCh, &writeWg)
	}

	// 启动监控协程
	go monitor(ctx, writeCh, dlSem, wrSem, cfg, &dlCount, &wrCount)

	// 启动日志协程
	go logProgress(ctx, fileSize, &downloadedBytes, &dlCount, &wrCount, startTime)

	// 启动哨兵协程：监听错误，首个错误触发 cancel()
	go func() {
		select {
		case err := <-errCh:
			fmt.Printf("\n[错误] %v\n", err)
			cancel()
		case <-ctx.Done():
		}
	}()

	// ---------- 发送分片任务 ----------
	go func() {
		for _, chunk := range chunks {
			select {
			case chunkCh <- chunk:
			case <-ctx.Done():
				return
			}
		}
		close(chunkCh) // 发送完毕，关闭 chunkCh
	}()

	// ---------- 等待下载完成，然后关闭 writeCh ----------
	go func() {
		downloadWg.Wait()
		close(writeCh) // 所有下载 worker 退出后，安全关闭 writeCh
	}()

	// ---------- 等待写入完成 ----------
	writeWg.Wait()

	// 检查是否出错
	if ctx.Err() != nil {
		return fmt.Errorf("下载过程中发生错误，已取消")
	}

	// ---------- 阶段5：收尾 ----------
	cancel() // 取消监控、日志、哨兵协程

	elapsed := time.Since(startTime).Seconds()
	avgSpeed := float64(fileSize) / elapsed / 1024 / 1024

	fmt.Printf("\n[完成] 下载完成！总计: %.2f MB, 耗时: %.1fs, 平均速度: %.1f MB/s\n",
		float64(fileSize)/1024/1024, elapsed, avgSpeed)

	completed = true // 标记成功，防止 defer 删除文件
	return nil
}

// =============================
// 入口
// =============================
func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}
