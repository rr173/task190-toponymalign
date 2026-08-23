// Command toponymalign 是「历史地图地名对齐证据复核台」服务入口。
//
// 支持 --smoke-test：不启动长驻服务，而是真实创建数据、执行核心闭环、
// 关闭并重开数据库验证持久化与重启恢复，最后以 0 退出。
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"task190-toponymalign/internal/httpapi"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/smoke"
	"task190-toponymalign/internal/store"
)

var (
	addr = flag.String("addr", ":8080", "HTTP 监听地址")
	db   = flag.String("db", "toponymalign.db", "SQLite 数据库文件路径")
	smokeTest = flag.Bool("smoke-test", false, "执行自检并退出，不启动服务")
)

func main() {
	flag.Parse()

	dir := filepath.Dir(*db)
	name := filepath.Base(*db)
	st, err := store.Open(dir, name)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer st.Close()

	if *smokeTest {
		if err := smoke.Run(st, filepath.Join(dir, name)); err != nil {
			log.Fatalf("自检失败: %v", err)
		}
		log.Println("smoke-test 通过")
		return
	}

	app := service.NewApp(st)
	srv := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.NewServer(app).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("toponymalign 服务启动于 %s（数据库 %s）", *addr, *db)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务异常: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("收到退出信号，正在关闭...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("关闭异常: %v", err)
	}
	log.Println("已退出")
}
