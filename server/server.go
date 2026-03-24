package server

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/tinohost/tinohost-agent/app/repo"
	"github.com/tinohost/tinohost-agent/constant"
	"github.com/tinohost/tinohost-agent/cron"
	"github.com/tinohost/tinohost-agent/global"
	"github.com/tinohost/tinohost-agent/i18n"
	"github.com/tinohost/tinohost-agent/init/app"
	"github.com/tinohost/tinohost-agent/init/business"
	"github.com/tinohost/tinohost-agent/init/cache"
	"github.com/tinohost/tinohost-agent/init/db"
	"github.com/tinohost/tinohost-agent/init/dir"
	"github.com/tinohost/tinohost-agent/init/firewall"
	"github.com/tinohost/tinohost-agent/init/hook"
	"github.com/tinohost/tinohost-agent/init/lang"
	"github.com/tinohost/tinohost-agent/init/log"
	"github.com/tinohost/tinohost-agent/init/migration"
	"github.com/tinohost/tinohost-agent/init/router"
	"github.com/tinohost/tinohost-agent/init/validator"
	"github.com/tinohost/tinohost-agent/init/viper"
	"github.com/tinohost/tinohost-agent/utils/encrypt"
	"github.com/tinohost/tinohost-agent/utils/re"
)

func Start() {
	re.Init()
	viper.Init()
	dir.Init()
	log.Init()
	db.Init()
	migration.Init()
	i18n.Init()
	cache.Init()
	app.Init()
	lang.Init()
	validator.Init()
	cron.Run()
	hook.Init()
	go firewall.Init()
	InitOthers()

	rootRouter := router.Routers()

	server := &http.Server{
		Handler: rootRouter,
	}

	if global.CONF.Base.Mode != "stable" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	if global.IsMaster {
		_ = os.Remove("/etc/tinohost/agent.sock")
		_ = os.Mkdir("/etc/tinohost", constant.DirPerm)
		listener, err := net.Listen("unix", "/etc/tinohost/agent.sock")
		if err != nil {
			panic(err)
		}
		business.Init()
		_ = server.Serve(listener)
		return
	}

	port := global.CONF.Base.Port
	if port == "" {
		port = "8443"
	}
	server.Addr = fmt.Sprintf("0.0.0.0:%s", port)

	business.Init()

	// Try HTTPS with SSL cert from settings, fall back to self-signed or HTTP
	settingRepo := repo.NewISettingRepo()
	certItem, certErr := settingRepo.Get(settingRepo.WithByKey("ServerCrt"))
	keyItem, keyErr := settingRepo.Get(settingRepo.WithByKey("ServerKey"))

	if certErr == nil && keyErr == nil && certItem.Value != "" && keyItem.Value != "" {
		cert, _ := encrypt.StringDecrypt(certItem.Value)
		key, _ := encrypt.StringDecrypt(keyItem.Value)
		if cert != "" && key != "" {
			tlsCert, err := tls.X509KeyPair([]byte(cert), []byte(key))
			if err == nil {
				server.TLSConfig = &tls.Config{
					Certificates: []tls.Certificate{tlsCert},
					MinVersion:   tls.VersionTLS12,
				}
				global.LOG.Infof("TinoHost Agent listening at https://0.0.0.0:%s", port)
				if err := server.ListenAndServeTLS("", ""); err != nil {
					panic(err)
				}
				return
			}
			global.LOG.Warnf("Failed to load TLS cert, falling back to HTTP: %s", err)
		}
	}

	// Fallback: plain HTTP (should be behind reverse proxy in production)
	global.LOG.Infof("TinoHost Agent listening at http://0.0.0.0:%s", port)
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
