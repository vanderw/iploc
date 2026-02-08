package main

import (
	"context"
	"fmt"
	"iploc/config"
	"iploc/iploc/provider"
	"iploc/iploc/provider/ipinfo"
	"iploc/iploc/storage"
	"iploc/tracer"
	"iploc/ver"
	"os"
	"strings"
	"syscall"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/vanderw/goskel/htp"
	"github.com/vanderw/goskel/log"
	"github.com/vanderw/goskel/reload"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
)

func main() {
	// -v
	if len(os.Args) > 1 {
		switch strings.ToLower(os.Args[1]) {
		case "-v", "--version", "version":
			ver.DisplayVersion()
			os.Exit(0)
		}
	}

	// config
	cnf, err := config.ReloadConfig("iploc.toml")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n %+v\n", cnf, cnf.Jaeger)

	// log
	lg := log.GetLogger(cnf.Log.Path,
		cnf.Log.File,
		cnf.Log.Level,
		int(cnf.Log.MaxSize),
		int(cnf.Log.MaxAge),
		int(cnf.Log.MaxBackup),
		cnf.Log.Localtime,
		cnf.Log.Compress)
	if lg == nil {
		panic("init logger failed")
	}
	defer log.Close()

	// jaeger
	tp, err := tracer.TracerProvider(fmt.Sprintf("%s:%d", cnf.Jaeger.Host, cnf.Jaeger.Port), cnf.Jaeger.Enabled)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			log.Error("shutdown tracer provider failed", zap.Error(err))
		}
	}()
	_, span := otel.Tracer("main").Start(context.Background(), "boot")

	// register providers
	for _, p := range cnf.Providers {
		if p.Name == ipinfo.NAME {
			provider.Register(p.Name, ipinfo.NewIpInfo(p.Url, p.Token))
		}
	}
	// init storage
	is := storage.NewIpStore(cnf.Storage.Name)
	go func() {
		err = is.Load()
		if err != nil {
			panic(err)
		}
	}()
	defer is.Close()

	// start http
	s := htp.NewServer("iploc", fmt.Sprintf("%s:%d", cnf.Http.Host, cnf.Http.Port), func(r *gin.Engine) error {
		r.Use(cors.Default())
		r.Use(otelgin.Middleware("iploc"))

		r.GET("/reload", onReload)
		geo := r.Group("/geo")
		{
			geo.GET("/", onRoot)
			geo.GET("/:ip", onIp)
		}
		return nil
	})
	s.Start()

	span.End()

	// install signal watcher
	chSig := reload.InstallSignal(syscall.SIGINT)
	sig := <-chSig
	lg.Debug("received signal", zap.String("signal", sig.String()))

	// stop http
	s.Stop()
}
