在Go中使用cron包做定时任务的步骤如下：

## 1. 安装cron包
```bash
go get github.com/robfig/cron/v3
```

## 2. 基本使用示例

### 基本定时任务
```go
package main

import (
    "fmt"
    "time"
    "github.com/robfig/cron/v3"
)

func main() {
    c := cron.New()
    
    // 每秒执行一次
    c.AddFunc("* * * * * *", func() {
        fmt.Println("每秒执行:", time.Now().Format("2006-01-02 15:04:05"))
    })
    
    // 每分钟执行一次
    c.AddFunc("0 * * * * *", func() {
        fmt.Println("每分钟执行:", time.Now().Format("2006-01-02 15:04:05"))
    })
    
    c.Start()
    
    // 防止主程序退出
    select {}
}
```

### 常见的cron表达式
```go
// 每5分钟执行一次
c.AddFunc("0 */5 * * * *", task)

// 每天早上9点执行
c.AddFunc("0 0 9 * * *", task)

// 每天凌晨1点执行
c.AddFunc("0 0 1 * * *", task)

// 每周一上午10:30执行
c.AddFunc("0 30 10 * * 1", task)

// 每月1号凌晨0点执行
c.AddFunc("0 0 0 1 * *", task)
```

## 3. 高级功能

### 使用预定义的调度器
```go
c := cron.New(cron.WithSeconds())  // 支持秒级精度
c := cron.New(cron.WithLocation(time.Local))  // 使用本地时区
```

### 带Job接口的任务
```go
type MyJob struct {
    Name string
}

func (j MyJob) Run() {
    fmt.Printf("Job %s 执行: %s\n", j.Name, time.Now().Format("15:04:05"))
}

func main() {
    c := cron.New()
    
    job := MyJob{Name: "测试任务"}
    c.AddJob("*/10 * * * * *", job)  // 每10秒执行
    
    c.Start()
    defer c.Stop()
    
    time.Sleep(1 * time.Minute)
}
```

### 获取任务ID并控制
```go
func main() {
    c := cron.New()
    
    // 添加任务并获取ID
    id, _ := c.AddFunc("* * * * * *", func() {
        fmt.Println("任务执行")
    })
    
    // 停止特定任务
    c.Remove(id)
    
    // 暂停所有任务
    c.Stop()
    
    // 恢复执行
    c.Start()
}
```

## 4. 实际应用示例

```go
package main

import (
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"
    "github.com/robfig/cron/v3"
)

func cleanupTask() {
    fmt.Println("执行清理任务:", time.Now().Format("2006-01-02 15:04:05"))
    // 在这里执行实际的清理逻辑
}

func backupTask() {
    fmt.Println("执行备份任务:", time.Now().Format("2006-01-02 15:04:05"))
    // 在这里执行实际的备份逻辑
}

func main() {
    c := cron.New(cron.WithLogger(
        cron.VerbosePrintfLogger(log.New(os.Stdout, "cron: ", log.LstdFlags)),
    ))
    
    // 每天凌晨2点执行清理
    c.AddFunc("0 0 2 * * *", cleanupTask)
    
    // 每小时执行一次备份
    c.AddFunc("0 0 * * * *", backupTask)
    
    // 每30秒执行一次健康检查
    c.AddFunc("*/30 * * * * *", func() {
        fmt.Println("系统健康检查:", time.Now().Format("15:04:05"))
    })
    
    c.Start()
    fmt.Println("Cron调度器已启动...")
    
    // 优雅关闭
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan
    
    fmt.Println("正在停止Cron调度器...")
    ctx := c.Stop()
    <-ctx.Done()
    fmt.Println("Cron调度器已停止")
}
```

## 5. Cron表达式格式
```
秒 分 时 日 月 星期
* * * * * *
| | | | | |
| | | | | +--- 星期 (0-6, 0=周日)
| | | | +----- 月 (1-12)
| | | +------- 日 (1-31)
| | +--------- 时 (0-23)
| +----------- 分 (0-59)
+------------- 秒 (0-59)
```

## 注意事项
1. 使用`cron.WithSeconds()`时表达式为6段，否则为5段（省略秒）
2. 确保主程序不会立即退出，可以使用`select{}`或信号监听
3. 复杂的任务逻辑建议封装为独立的函数或结构体方法
4. 生产环境建议添加日志记录和错误处理