package main

import (
	"fmt"
	"iploc/config"
	"iploc/iploc/provider"
	"iploc/iploc/provider/ipinfo"
	"iploc/ver"
	"os"
	"strings"
	"syscall"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/vanderw/goskel/htp"
	"github.com/vanderw/goskel/log"
	"github.com/vanderw/goskel/reload"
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
	fmt.Printf("%+v", cnf)
	// register
	for _, p := range cnf.Providers {
		if p.Name == ipinfo.NAME {
			provider.Register(p.Name, ipinfo.NewIpInfo(p.Url, p.Token))
		}
	}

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

	// start http
	s := htp.NewServer("iploc", fmt.Sprintf("%s:%d", cnf.Http.Host, cnf.Http.Port), func(r *gin.Engine) error {
		r.Use(cors.Default())
		r.GET("/", onRoot)
		r.GET("/:ip", onIp)
		return nil
	})
	s.Start()

	chSig := reload.InstallSignal(syscall.SIGINT)
	sig := <-chSig
	lg.Debug("received signal", zap.String("signal", sig.String()))
	s.Stop()
}
