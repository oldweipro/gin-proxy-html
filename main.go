package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kardianos/service"
)

// 服务配置
type ServiceConfig struct {
	Name        string
	DisplayName string
	Description string
	Port        string
	StaticPath  string // 静态文件路径
}

// 程序结构体，实现service.Interface接口
type Program struct {
	config ServiceConfig
	server *http.Server
}

// 实现service.Interface的Start方法
func (p *Program) Start(s service.Service) error {
	log.Println("服务启动中...")
	go p.run()
	return nil
}

// 实现service.Interface的Stop方法
func (p *Program) Stop(s service.Service) error {
	log.Println("服务停止中...")

	// 优雅关闭服务器
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if p.server != nil {
		return p.server.Shutdown(ctx)
	}
	return nil
}

// 运行Gin服务
func (p *Program) run() {
	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 创建Gin引擎
	r := gin.Default()

	// 检查静态文件目录是否存在
	if _, err := os.Stat(p.config.StaticPath); err == nil {
		log.Printf("静态文件目录: %s", p.config.StaticPath)

		// 服务静态文件
		r.Static("/assets", p.config.StaticPath+"/assets")
		r.StaticFile("/favicon.ico", p.config.StaticPath+"/favicon.ico")

		// 处理Vue Router的history模式，所有路由都返回index.html
		r.NoRoute(func(c *gin.Context) {
			// 如果请求的是API路径，返回404
			if gin.IsDebugging() || c.Request.URL.Path[:4] == "/api" {
				c.JSON(404, gin.H{"error": "Not Found"})
				return
			}

			// 对于其他路径，返回index.html让Vue Router处理
			c.File(p.config.StaticPath + "/index.html")
		})

		// 根路径返回index.html
		r.GET("/", func(c *gin.Context) {
			c.File(p.config.StaticPath + "/index.html")
		})
	} else {
		log.Printf("静态文件目录不存在: %s", p.config.StaticPath)
		// 如果没有静态文件，显示默认页面
		r.GET("/", func(c *gin.Context) {
			c.HTML(http.StatusOK, "", `
<!DOCTYPE html>
<html>
<head>
    <title>Gin Proxy HTML Service</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
        .container { max-width: 600px; margin: 0 auto; background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        .status { color: #28a745; font-weight: bold; }
        .info { background: #e7f3ff; padding: 15px; border-radius: 4px; margin: 20px 0; }
        .code { background: #f8f9fa; padding: 10px; border-radius: 4px; font-family: monospace; margin: 10px 0; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 Gin Proxy HTML Service</h1>
        <p class="status">✅ 服务运行正常</p>
        <p>当前时间: <strong>`+time.Now().Format("2006-01-02 15:04:05")+`</strong></p>
        
        <div class="info">
            <h3>📁 静态文件配置</h3>
            <p>静态文件目录: <code>`+p.config.StaticPath+`</code></p>
            <p>请将你的Vue项目打包后的 <strong>dist</strong> 文件夹内容放到上述目录中。</p>
        </div>
        
        <div class="info">
            <h3>🔗 可用端点</h3>
            <p><a href="/health">/health</a> - 健康检查</p>
            <p><a href="/api/info">/api/info</a> - API信息</p>
        </div>
    </div>
</body>
</html>`)
		})
	}

	// API路由组
	api := r.Group("/api")
	{
		api.GET("/info", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"service": "Gin Proxy HTML Service",
				"version": "1.0.0",
				"time":    time.Now().Format("2006-01-02 15:04:05"),
				"static":  p.config.StaticPath,
			})
		})

		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status": "healthy",
				"time":   time.Now().Format("2006-01-02 15:04:05"),
			})
		})
	}

	// 兼容旧的健康检查端点
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().Format("2006-01-02 15:04:05"),
		})
	})

	// 创建HTTP服务器
	p.server = &http.Server{
		Addr:    ":" + p.config.Port,
		Handler: r,
	}

	log.Printf("服务启动在端口 %s", p.config.Port)
	if _, err := os.Stat(p.config.StaticPath); err == nil {
		log.Printf("静态文件服务: http://localhost:%s", p.config.Port)
	}

	// 启动服务器
	if err := p.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

func main() {
	// 获取当前执行文件的目录
	execDir, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	execPath := filepath.Dir(execDir)

	// 服务配置
	config := ServiceConfig{
		Name:        "gin-proxy-html-service",
		DisplayName: "Gin Proxy HTML Service",
		Description: "基于Gin框架的Web代理服务，支持Vue前端代理",
		Port:        "8300",
		StaticPath:  filepath.Join(execPath, "dist"), // 默认使用同目录下的dist文件夹
	}

	// 创建程序实例
	prg := &Program{
		config: config,
	}

	// 服务配置
	serviceConfig := &service.Config{
		Name:        config.Name,
		DisplayName: config.DisplayName,
		Description: config.Description,
		Arguments:   []string{},
	}

	// 创建服务
	s, err := service.New(prg, serviceConfig)
	if err != nil {
		log.Fatal(err)
	}

	// 检查命令行参数
	if len(os.Args) > 1 {
		action := os.Args[1]
		switch action {
		case "install":
			// 先安装服务
			fmt.Println("正在安装服务...")
			err = s.Install()
			if err != nil {
				log.Fatalf("安装服务失败: %v", err)
			}
			fmt.Println("服务安装成功")

			// 等待一下确保服务安装完成
			time.Sleep(2 * time.Second)

			// 自动启动服务
			fmt.Println("正在启动服务...")
			err = s.Start()
			if err != nil {
				fmt.Printf("警告: 启动服务时出现错误: %v\n", err)
				fmt.Println("你可以手动运行启动命令: start")
			} else {
				fmt.Println("服务启动成功")
				fmt.Printf("服务已在端口 %s 上运行\n", config.Port)
				fmt.Printf("访问 http://localhost:%s 测试服务\n", config.Port)
			}

		case "install-only":
			// 只安装服务，不启动
			fmt.Println("正在安装服务...")
			err = s.Install()
			if err != nil {
				log.Fatalf("安装服务失败: %v", err)
			}
			fmt.Println("服务安装成功")
			fmt.Printf("使用 '%s start' 启动服务\n", os.Args[0])

		case "uninstall":
			// 先尝试停止服务
			fmt.Println("正在停止服务...")
			err = s.Stop()
			if err != nil {
				// 如果停止失败，给出警告但继续卸载
				fmt.Printf("警告: 停止服务时出现错误: %v\n", err)
			} else {
				fmt.Println("服务已停止")
			}

			// 等待一下确保服务完全停止
			time.Sleep(2 * time.Second)

			// 卸载服务
			fmt.Println("正在卸载服务...")
			err = s.Uninstall()
			if err != nil {
				log.Fatalf("卸载服务失败: %v", err)
			}
			fmt.Println("服务卸载成功")

		case "start":
			err = s.Start()
			if err != nil {
				log.Fatalf("启动服务失败: %v", err)
			}
			fmt.Println("服务启动成功")

		case "stop":
			err = s.Stop()
			if err != nil {
				log.Fatalf("停止服务失败: %v", err)
			}
			fmt.Println("服务停止成功")

		case "restart":
			err = s.Restart()
			if err != nil {
				log.Fatalf("重启服务失败: %v", err)
			}
			fmt.Println("服务重启成功")

		case "status":
			// 检查服务状态
			status, err := s.Status()
			if err != nil {
				fmt.Printf("获取服务状态失败: %v\n", err)
				return
			}

			var statusText string
			switch status {
			case service.StatusRunning:
				statusText = "运行中"
			case service.StatusStopped:
				statusText = "已停止"
			case service.StatusUnknown:
				statusText = "未知状态"
			default:
				statusText = "未知状态"
			}

			fmt.Printf("服务状态: %s\n", statusText)

			// 如果服务运行中，尝试访问健康检查端点
			if status == service.StatusRunning {
				fmt.Printf("正在检查服务健康状态...")
				client := &http.Client{Timeout: 5 * time.Second}
				resp, err := client.Get(fmt.Sprintf("http://localhost:%s/health", config.Port))
				if err != nil {
					fmt.Printf(" 失败 (%v)\n", err)
				} else {
					resp.Body.Close()
					if resp.StatusCode == 200 {
						fmt.Println(" 健康")
					} else {
						fmt.Printf(" 异常 (HTTP %d)\n", resp.StatusCode)
					}
				}
			}

		case "help", "-h", "--help":
			fmt.Println("Gin Proxy HTML Service - 服务管理工具")
			fmt.Println()
			fmt.Println("使用方法:")
			fmt.Printf("  %s [命令]\n", os.Args[0])
			fmt.Println()
			fmt.Println("可用命令:")
			fmt.Println("  install      - 安装并启动系统服务")
			fmt.Println("  install-only - 仅安装系统服务（不启动）")
			fmt.Println("  uninstall    - 停止并卸载系统服务")
			fmt.Println("  start        - 启动服务")
			fmt.Println("  stop         - 停止服务")
			fmt.Println("  restart      - 重启服务")
			fmt.Println("  status       - 查看服务状态")
			fmt.Println("  help         - 显示帮助信息")
			fmt.Println()
			fmt.Println("示例:")
			fmt.Printf("  sudo %s install       # 安装并启动服务\n", os.Args[0])
			fmt.Printf("  sudo %s install-only  # 仅安装服务\n", os.Args[0])
			fmt.Printf("  sudo %s start         # 启动服务\n", os.Args[0])
			fmt.Printf("  %s status             # 查看服务状态\n", os.Args[0])
			fmt.Printf("  %s                    # 直接运行（调试模式）\n", os.Args[0])

		default:
			fmt.Printf("未知命令: %s\n", action)
			fmt.Println()
			fmt.Printf("运行 '%s help' 查看可用命令\n", os.Args[0])
		}
		return
	}

	// 如果没有指定命令，则以普通模式或服务模式运行
	if service.Interactive() {
		// 交互模式（直接运行）
		fmt.Printf("以交互模式运行服务在端口 %s\n", config.Port)
		fmt.Println("按 Ctrl+C 停止服务")

		// 创建程序实例并启动
		go prg.run()

		// 等待中断信号
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		fmt.Println("\n正在关闭服务...")
		prg.Stop(s)
		fmt.Println("服务已关闭")
	} else {
		// 服务模式运行
		err = s.Run()
		if err != nil {
			log.Fatal(err)
		}
	}
}
