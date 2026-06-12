package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"user-management-api/internal/config"
	"user-management-api/internal/routes"
	"user-management-api/internal/validation"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Module interface {
	Routes() routes.AllRoutes
}
type application struct {
	config  *config.Config
	router  *gin.Engine
	modules []Module
}

func NewApp(cfg *config.Config) *application {

	if err := validation.InitializeValidator(); err != nil {
		log.Fatalf("Error initializing validator: %v", err)
	}
	LoadEnv()

	// r := gin.New()
	r := gin.Default()

	modules := []Module{
		NewUserModule(),
	}

	routes.RegisterAllRoutes(r, getModules(modules)...)
	return &application{
		config:  cfg,
		router:  r,
		modules: modules,
	}
}

func (a *application) Run() error {
	server := &http.Server{
		Addr:    a.config.ServerPort,
		Handler: a.router,
	}

	errChan := make(chan os.Signal, 1)
	//syscall.SIGINT là tín hiệu khi ấn Ctrl + C
	//syscall.SIGTERM là tín hiệu khi kết thúc tiến trình
	//syscall.SIGHUP là tín hiệu khi tắt terminal
	signal.Notify(errChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalln("listen: ", err)
		}
	}()

	// sig := <-errChan
	<-errChan
	// fmt.Println("Caught signal:", sig)
	log.Println("Server is shutting down...")
	//Tạo một context với timeout để cho phép các kết nối hiện tại kết thúc
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	//Tắt server
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println(" Server exited Gracefully")

	return nil

}

func getModules(modules []Module) []routes.AllRoutes {
	routeList := make([]routes.AllRoutes, 0, len(modules))
	for _, module := range modules {
		routeList = append(routeList, module.Routes())
	}
	return routeList
}

func LoadEnv() {

	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file:", err)
	}
}
