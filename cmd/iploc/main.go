package main

import (
	"context"
	"fmt"
	"iploc/config"
	"iploc/iploc/provider"
	"iploc/iploc/provider/ipinfo"
	"iploc/iploc/storage"
	"iploc/ver"
	"os"
	"strings"
	"syscall"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/vanderw/goskel/htp"
	"github.com/vanderw/goskel/log"
	"github.com/vanderw/goskel/reload"
	"github.com/vanderw/goskel/tracer"
	"go.uber.org/zap"
)

var telp tracer.TelemetryProvider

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
	fmt.Printf("%+v\n %+v\n", cnf.Log, cnf.Tracer)

	// log
	lg := log.GetLogger(cnf.Log.Path,
		cnf.Log.File,
		cnf.Log.Level,
		int(cnf.Log.Msize),
		int(cnf.Log.Mage),
		int(cnf.Log.Mbackup),
		cnf.Log.Localtime,
		cnf.Log.Compress)
	if lg == nil {
		panic("init logger failed")
	}

	// tracer grafana
	ctx := context.Background()
	if cnf.Tracer.Enabled {
		telp, err = tracer.NewTelemetry(ctx, cnf.Tracer.Name, cnf.Tracer.Version, fmt.Sprintf("%s:%d", cnf.Tracer.Host, cnf.Tracer.Port))
		if err != nil {
			log.Error("create telemetry failed", zap.Error(err))
			telp = tracer.NewNoopTelemetry(cnf.Tracer.Name)
		}
	} else {
		telp = tracer.NewNoopTelemetry(cnf.Tracer.Name)
	}

	telp.Info("booting")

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

	defer func() {
		is.Close()
		log.Close()
		telp.Shutdown(ctx)
	}()

	// start http
	s := htp.NewServer("iploc", fmt.Sprintf("%s:%d", cnf.Http.Host, cnf.Http.Port), func(r *gin.Engine) error {
		r.Use(cors.Default())
		r.Use(telp.LogRequest())
		r.Use(telp.MeterRequestDuration())
		r.Use(telp.MeterRequestInFlight())

		r.GET("/reload", onReload)
		geo := r.Group("/geo")
		{
			geo.GET("/", onRoot)
			geo.GET("/:ip", onIp)
		}
		return nil
	})
	s.Start()

	// install signal watcher
	chSig := reload.InstallSignal(syscall.SIGINT)
	sig := <-chSig
	lg.Debug("received signal", zap.String("signal", sig.String()))

	// stop http
	s.Stop()
}
